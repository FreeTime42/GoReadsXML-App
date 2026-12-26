package appxml

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type memTailJob struct {
	outPath string
	data    []byte
}

func winLongPath(p string) string {
	if runtime.GOOS != "windows" || strings.HasPrefix(p, `\\?\`) {
		return p
	}
	abs, err := filepath.Abs(p)
	if err != nil || len(abs) < 220 {
		return p
	}
	return `\\?\` + abs
}

func resolveXZPackerBin() (string, string, error) {
	for _, bin := range []string{"xz", `C:\Program Files\Git\usr\bin\xz.exe`, `C:\Program Files (x86)\Git\usr\bin\xz.exe`} {
		if lp, err := exec.LookPath(bin); err == nil {
			return "xz", lp, nil
		}
	}
	for _, bin := range []string{"7z", "7za", `C:\Program Files\7-Zip\7z.exe`, `C:\Program Files (x86)\7-Zip\7z.exe`} {
		if lp, err := exec.LookPath(bin); err == nil {
			return "7z", lp, nil
		}
	}
	return "", "", fmt.Errorf("не найден упаковщик xz или 7z")
}

// verifyXZFileIntegrity checks XZ magic header (\xFD7zXZ\x00) and XZ stream footer (YZ) so truncated files are rejected.
func verifyXZFileIntegrity(p string) bool {
	f, err := os.Open(winLongPath(p)) // #nosec G304
	if err != nil {
		return false
	}
	defer func() { _ = f.Close() }()
	st, err := f.Stat()
	if err != nil || st.Size() < 32 {
		return false
	}
	var hdr [6]byte
	if _, err := io.ReadFull(f, hdr[:]); err != nil || string(hdr[:]) != "\xfd7zXZ\x00" {
		return false
	}
	var ftr [2]byte
	if _, err := f.ReadAt(ftr[:], st.Size()-2); err != nil || ftr[0] != 'Y' || ftr[1] != 'Z' {
		return false
	}
	return true
}

var xzTmpSeq atomic.Uint64

func compressBytesDirectXZ(ctx context.Context, kind, binPath string, rawData []byte) ([]byte, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	var outBuf bytes.Buffer
	var cmd *exec.Cmd
	var tmpPart string
	if kind == "xz" {
		cmd = exec.CommandContext(ctx, binPath, "-c", "-1")
		cmd.Stdin = bytes.NewReader(rawData)
		cmd.Stdout = &outBuf
	} else {
		tmpPart = filepath.Join(os.TempDir(), fmt.Sprintf("grx_%d_%d.xz", os.Getpid(), xzTmpSeq.Add(1)))
		defer func() { _ = os.Remove(tmpPart) }()
		cmd = exec.CommandContext(ctx, binPath, "a", "-txz", "-mx=1", "-si", tmpPart)
		cmd.Stdin = bytes.NewReader(rawData)
	}
	hideCmdWindow(cmd)
	cmd.WaitDelay = 100 * time.Millisecond
	cmd.Cancel = func() error {
		if cmd.Process != nil {
			return cmd.Process.Kill()
		}
		return nil
	}
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	var res []byte
	if tmpPart != "" {
		b, rErr := os.ReadFile(tmpPart) // #nosec G304
		if rErr != nil {
			return nil, rErr
		}
		res = b
	} else {
		res = outBuf.Bytes()
	}
	if len(res) < 32 || string(res[:6]) != "\xfd7zXZ\x00" || res[len(res)-2] != 'Y' || res[len(res)-1] != 'Z' {
		return nil, fmt.Errorf("некорректный поток XZ (%d байт)", len(res))
	}
	return res, nil
}

// appendMemChunkToXZ compresses rawData in memory and appends a verified XZ stream directly to outPath.
func appendMemChunkToXZ(ctx context.Context, kind, binPath string, rawData []byte, outPath string) (int64, error) {
	lOut := winLongPath(outPath)
	_ = os.MkdirAll(filepath.Dir(lOut), 0o750)
	comp, err := compressBytesDirectXZ(ctx, kind, binPath, rawData)
	if err != nil {
		return 0, err
	}
	fOut, fErr := os.OpenFile(lOut, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600) // #nosec G304
	if fErr != nil {
		return 0, fErr
	}
	n, wErr := fOut.Write(comp)
	cErr := fOut.Close()
	if wErr != nil {
		return 0, wErr
	}
	if cErr != nil {
		return 0, cErr
	}
	return int64(n), nil
}

func packMemTailsPool(ctx context.Context, tails []memTailJob, packedBytes *atomic.Int64, onStep func(done, total int)) error {
	if len(tails) == 0 {
		return nil
	}
	kind, binPath, err := resolveXZPackerBin()
	if err != nil {
		return err
	}
	sort.Slice(tails, func(i, j int) bool { return len(tails[i].data) > len(tails[j].data) })
	jobs := make(chan memTailJob, len(tails))
	for _, t := range tails {
		jobs <- t
	}
	close(jobs)

	workers := max(runtime.NumCPU(), 2)
	var doneCnt atomic.Int64
	var firstErr error
	var errOnce sync.Once
	var wg sync.WaitGroup
	total := len(tails)

	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				if ctx.Err() != nil {
					_ = os.Remove(winLongPath(job.outPath))
					continue
				}
				w, pErr := appendMemChunkToXZ(ctx, kind, binPath, job.data, job.outPath)
				job.data = nil
				if pErr != nil || !verifyXZFileIntegrity(job.outPath) {
					_ = os.Remove(winLongPath(job.outPath))
					if ctx.Err() == nil {
						if pErr == nil {
							pErr = fmt.Errorf("файл не прошёл проверку целостности XZ")
						}
						errOnce.Do(func() { firstErr = fmt.Errorf("%s: %w", filepath.Base(job.outPath), pErr) })
					}
					continue
				}
				packedBytes.Add(w)
				d := int(doneCnt.Add(1))
				if onStep != nil && (d%10 == 0 || d == total) {
					onStep(d, total)
				}
			}
		}()
	}
	wg.Wait()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return firstErr
}
