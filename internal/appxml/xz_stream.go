package appxml

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type prefetchChunk struct {
	buf *[]byte
	n   int
	err error
}

type asyncPrefetchReader struct {
	ch      chan prefetchChunk
	pool    *sync.Pool
	cur     prefetchChunk
	off     int
	done    bool
	closeFn func() error
	readOut *atomic.Int64
}

func newAsyncPrefetchReader(src io.ReadCloser, readOut *atomic.Int64) *asyncPrefetchReader {
	pool := &sync.Pool{New: func() any {
		b := make([]byte, 4*1024*1024)
		return &b
	}}
	r := &asyncPrefetchReader{ch: make(chan prefetchChunk, 16), pool: pool, closeFn: src.Close, readOut: readOut}
	go func() {
		defer close(r.ch)
		for {
			bp := pool.Get().(*[]byte)
			n, err := io.ReadFull(src, *bp)
			if n > 0 {
				readOut.Add(int64(n))
			}
			if err == io.EOF || err == io.ErrUnexpectedEOF {
				err = io.EOF
			}
			r.ch <- prefetchChunk{buf: bp, n: n, err: err}
			if err != nil {
				return
			}
		}
	}()
	return r
}

func (r *asyncPrefetchReader) Read(p []byte) (int, error) {
	if r.done {
		return 0, io.EOF
	}
	for r.off >= r.cur.n {
		if r.cur.buf != nil {
			r.pool.Put(r.cur.buf)
			r.cur.buf = nil
		}
		if r.cur.err != nil {
			r.done = true
			return 0, r.cur.err
		}
		nxt, ok := <-r.ch
		if !ok {
			r.done = true
			return 0, io.EOF
		}
		r.cur = nxt
		r.off = 0
	}
	raw := *r.cur.buf
	n := copy(p, raw[r.off:r.cur.n])
	r.off += n
	return n, nil
}

func (r *asyncPrefetchReader) Close() error { return r.closeFn() }

func inspectXZFooter(xzPath string, compSize int64) (blocks int, rawSize int64) {
	f, err := os.Open(xzPath) // #nosec G304
	if err != nil || compSize < 24 {
		return 1, compSize * 6
	}
	defer func() { _ = f.Close() }()
	var foot [12]byte
	if _, err := f.ReadAt(foot[:], compSize-12); err != nil || foot[10] != 'Y' || foot[11] != 'Z' {
		return 1, compSize * 6
	}
	backSize := (int64(binary.LittleEndian.Uint32(foot[4:8])) + 1) * 4
	idxOff := compSize - 12 - backSize
	if idxOff < 0 || backSize > 16*1024*1024 {
		return 1, compSize * 6
	}
	idxBuf := make([]byte, backSize)
	if _, err := f.ReadAt(idxBuf, idxOff); err != nil || idxBuf[0] != 0x00 {
		return 1, compSize * 6
	}
	recsU, n0 := binary.Uvarint(idxBuf[1:])
	if n0 <= 0 {
		return 1, compSize * 6
	}
	recs := int(min(recsU, 1_000_000))
	pos := 1 + n0
	var totalRaw uint64
	for range recs {
		_, n1 := binary.Uvarint(idxBuf[pos:])
		if n1 <= 0 {
			break
		}
		pos += n1
		uncomp, n2 := binary.Uvarint(idxBuf[pos:])
		if n2 <= 0 {
			break
		}
		pos += n2
		totalRaw += uncomp
	}
	if totalRaw > 0 {
		return max(recs, 1), int64(min(totalRaw, 1<<62))
	}
	return max(recs, 1), compSize * 6
}

func watch7zStderrProgress(r io.ReadCloser, pctBits *atomic.Uint64) {
	defer func() { _ = r.Close() }()
	buf := make([]byte, 512)
	var acc []byte
	for {
		n, err := r.Read(buf)
		if n > 0 {
			acc = append(acc, buf[:n]...)
			if len(acc) > 128 {
				acc = acc[len(acc)-128:]
			}
			for i := len(acc) - 1; i >= 0; i-- {
				if acc[i] == '%' && i > 0 {
					j := i - 1
					for j >= 0 && acc[j] >= '0' && acc[j] <= '9' {
						j--
					}
					if v, pErr := strconv.Atoi(string(acc[j+1 : i])); pErr == nil && v >= 0 && v <= 100 {
						pctBits.Store(uint64(v * 10))
						break
					}
				}
			}
		}
		if err != nil {
			return
		}
	}
}

func local7zCandidates() []string {
	root := resolveProjectRoot()
	return []string{
		filepath.Join(root, "bin", "7z.exe"),
		filepath.Join(root, "bin", "7za.exe"),
		"7z", "7za",
		`C:\Program Files\7-Zip\7z.exe`,
		`C:\Program Files (x86)\7-Zip\7z.exe`,
	}
}

// ResolveXZTool finds an available .xz decompressor binary (7z or xz) and returns its name.
func ResolveXZTool() string {
	for _, bin := range local7zCandidates() {
		if _, err := exec.LookPath(bin); err == nil {
			return "7z"
		}
	}
	for _, bin := range []string{"xz", `C:\Program Files\Git\usr\bin\xz.exe`, `C:\Program Files (x86)\Git\usr\bin\xz.exe`} {
		if _, err := exec.LookPath(bin); err == nil {
			return "xz"
		}
	}
	return ""
}

func buildDirectXZCmd(ctx context.Context, xzPath string, blocks int) (*exec.Cmd, bool, error) {
	isBranchSlice := strings.Contains(filepath.ToSlash(xzPath), "/archives/")
	if blocks > 1 || isBranchSlice {
		for _, bin := range []string{"xz", `C:\Program Files\Git\usr\bin\xz.exe`, `C:\Program Files (x86)\Git\usr\bin\xz.exe`} {
			if lp, err := exec.LookPath(bin); err == nil {
				return exec.CommandContext(ctx, lp, "-dc", "-T0", xzPath), false, nil
			}
		}
	}
	for _, bin := range local7zCandidates() {
		if lp, err := exec.LookPath(bin); err == nil {
			return exec.CommandContext(ctx, lp, "e", "-so", "-bsp2", xzPath), true, nil
		}
	}
	for _, bin := range []string{"xz", `C:\Program Files\Git\usr\bin\xz.exe`, `C:\Program Files (x86)\Git\usr\bin\xz.exe`} {
		if lp, err := exec.LookPath(bin); err == nil {
			return exec.CommandContext(ctx, lp, "-dc", "-T0", xzPath), false, nil
		}
	}
	return nil, false, fmt.Errorf("не найден распаковщик .xz (установите 7-Zip или положите 7z.exe/7za.exe в bin/)")
}

// OpenXZStreamWithProgress streams xzPath directly and kills child process immediately on cancel.
func OpenXZStreamWithProgress(ctx context.Context, xzPath string) (io.ReadCloser, func() float64, func() error, error) {
	st, err := os.Stat(xzPath)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("stat archive: %w", err)
	}
	blocks, rawBytes := inspectXZFooter(xzPath, st.Size())
	estRaw := float64(max(rawBytes, 1))
	cmd, has7zProg, cmdErr := buildDirectXZCmd(ctx, xzPath, blocks)
	if cmdErr != nil {
		return nil, nil, nil, cmdErr
	}
	hideCmdWindow(cmd)
	cmd.WaitDelay = 100 * time.Millisecond
	cmd.Cancel = func() error {
		if cmd.Process != nil {
			return cmd.Process.Kill()
		}
		return nil
	}
	stdout, pipeErr := cmd.StdoutPipe()
	if pipeErr != nil {
		return nil, nil, nil, fmt.Errorf("stdout pipe: %w", pipeErr)
	}
	var pctTimes10 atomic.Uint64
	if has7zProg {
		if stderr, sErr := cmd.StderrPipe(); sErr == nil {
			go watch7zStderrProgress(stderr, &pctTimes10)
		}
	}
	if startErr := cmd.Start(); startErr != nil {
		return nil, nil, nil, fmt.Errorf("start xz stream: %w", startErr)
	}
	var readOut atomic.Int64
	prefetch := newAsyncPrefetchReader(stdout, &readOut)
	pctFn := func() float64 {
		if has7zProg {
			v := float64(pctTimes10.Load()) / 10.0
			if v > 99.9 {
				return 99.9
			}
			return v
		}
		p := (float64(readOut.Load()) / estRaw) * 100.0
		if p > 99.9 {
			return 99.9
		}
		return p
	}
	waitFn := func() error {
		if wErr := cmd.Wait(); wErr != nil {
			return fmt.Errorf("xz stream exit: %w", wErr)
		}
		return nil
	}
	return prefetch, pctFn, waitFn, nil
}
