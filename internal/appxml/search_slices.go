package appxml

import (
	"bufio"
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"
)

func sliceTSVPathForForum(slicesDir, forum string) string {
	segs := splitForumSegments(forum)
	if len(segs) == 0 {
		segs = []string{"NoCat"}
	}
	if len(segs) == 1 {
		return filepath.Join(slicesDir, segs[0], segs[0]+".tsv")
	}
	return filepath.Join(append([]string{slicesDir}, append(segs[:len(segs)-1], segs[len(segs)-1]+".tsv")...)...)
}

// GetSearchSlicesStats returns count of modular .tsv files and total bytes in local_data/xml/slices.
func GetSearchSlicesStats(rootDir string) (int, int64, time.Time) {
	slicesDir := filepath.Join(rootDir, "local_data", "xml", "slices")
	cnt := 0
	var bytes int64
	var newest time.Time
	_ = filepath.WalkDir(slicesDir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(strings.ToLower(d.Name()), ".tsv") {
			cnt++
			if info, iErr := d.Info(); iErr == nil {
				bytes += info.Size()
				if info.ModTime().After(newest) {
					newest = info.ModTime()
				}
			}
		}
		return nil
	})
	return cnt, bytes, newest
}

// BuildSearchSlicesFromTSV splits full_index.tsv into local_data/xml/slices/**/*.tsv and removes full_index.tsv.
func BuildSearchSlicesFromTSV(ctx context.Context, rootDir string, onProg func(pct float64, msg string)) (int, error) {
	xmlDir := filepath.Join(rootDir, "local_data", "xml")
	srcPath := filepath.Join(xmlDir, "full_index.tsv")
	f, err := os.Open(srcPath) // #nosec G304
	if err != nil {
		return 0, err
	}
	defer func() { _ = f.Close() }()

	finalDir := filepath.Join(xmlDir, "slices")
	tmpDir := finalDir + ".tmp"
	_ = os.RemoveAll(tmpDir)
	_ = os.MkdirAll(tmpDir, 0o750)

	bufs := make(map[string]*strings.Builder, 512)
	created := make(map[string]bool, 512)
	bufBytes, done, lastTick := 0, 0, time.Now()

	flushAll := func() error {
		for outP, sb := range bufs {
			if sb.Len() == 0 {
				continue
			}
			if !created[outP] {
				_ = os.MkdirAll(filepath.Dir(outP), 0o750)
				created[outP] = true
			}
			of, oErr := os.OpenFile(outP, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600) // #nosec G304
			if oErr != nil {
				return oErr
			}
			_, wErr := of.WriteString(sb.String())
			_ = of.Close()
			if wErr != nil {
				return wErr
			}
			sb.Reset()
		}
		bufBytes = 0
		return nil
	}

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 128*1024), 4*1024*1024)
	for sc.Scan() {
		if ctx.Err() != nil {
			_ = os.RemoveAll(tmpDir)
			return 0, ctx.Err()
		}
		line := sc.Text()
		t1 := strings.IndexByte(line, '\t')
		if t1 <= 0 {
			continue
		}
		rest := line[t1+1:]
		t2 := strings.IndexByte(rest, '\t')
		if t2 < 0 {
			continue
		}
		outP := sliceTSVPathForForum(tmpDir, rest[:t2])
		sb := bufs[outP]
		if sb == nil {
			sb = new(strings.Builder)
			bufs[outP] = sb
		}
		sb.WriteString(line)
		sb.WriteByte('\n')
		bufBytes += len(line) + 1
		done++
		if bufBytes >= 32*1024*1024 {
			if fErr := flushAll(); fErr != nil {
				_ = os.RemoveAll(tmpDir)
				return 0, fErr
			}
		}
		if onProg != nil && time.Since(lastTick) >= 350*time.Millisecond {
			lastTick = time.Now()
			onProg(85.0, fmt.Sprintf("[Проход 2/2] Нарезка по папкам: %d строк • Веток: %d", done, len(created)))
		}
	}
	if fErr := flushAll(); fErr != nil {
		_ = os.RemoveAll(tmpDir)
		return 0, fErr
	}
	_ = f.Close()
	_ = os.RemoveAll(finalDir)
	if rErr := os.Rename(tmpDir, finalDir); rErr != nil {
		return 0, rErr
	}
	_ = os.Remove(srcPath)
	debug.FreeOSMemory()
	return len(created), nil
}
