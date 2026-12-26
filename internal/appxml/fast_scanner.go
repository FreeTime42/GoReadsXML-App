package appxml

import (
	"bytes"
	"context"
	"fmt"
	"html"
	"io"
	"runtime"
	"strconv"
	"time"
)

// FormatProgressLine renders a Russian progress string with elapsed and estimated remaining time.
func FormatProgressLine(scanned int, pct float64, elapsed time.Duration, extra string) string {
	elSec := int(elapsed.Seconds())
	etaStr := "расчёт..."
	if pct >= 1.5 && elSec >= 2 {
		rem := int(float64(elSec)*(100.0/pct)) - elSec
		etaStr = "~" + formatDurationRU(rem)
	}
	return fmt.Sprintf("%.1f%% | Прочитано: %d | Прошло: %s | Осталось: %s%s", pct, scanned, formatDurationRU(elSec), etaStr, extra)
}

func extractAttrFast(b, key []byte) string {
	i := bytes.Index(b, key)
	if i < 0 {
		return ""
	}
	val := b[i+len(key):]
	q := bytes.IndexByte(val, '"')
	if q < 0 {
		return ""
	}
	return string(val[:q])
}

func extractTagFast(b, openPref, closeTag []byte) string {
	i := bytes.Index(b, openPref)
	if i < 0 {
		return ""
	}
	gt := bytes.IndexByte(b[i:], '>')
	if gt < 0 {
		return ""
	}
	start := i + gt + 1
	j := bytes.Index(b[start:], closeTag)
	if j < 0 {
		return ""
	}
	raw := string(b[start : start+j])
	if bytes.IndexByte(b[start:start+j], '&') >= 0 {
		raw = html.UnescapeString(raw)
	}
	return stripCDATA(raw)
}

func parseFastTorrentBlock(raw []byte) RawTorrent {
	head := raw
	if len(head) > 512 {
		head = head[:512]
	}
	sz, _ := strconv.ParseInt(extractAttrFast(head, []byte(`size="`)), 10, 64)
	if cs := bytes.Index(raw, []byte("<content")); cs >= 0 {
		raw = raw[:cs]
	}
	return RawTorrent{
		ID:           extractAttrFast(head, []byte(`id="`)),
		SizeBytes:    sz,
		RegisteredAt: extractAttrFast(head, []byte(`registred_at="`)),
		Hash:         extractAttrFast(raw, []byte(`hash="`)),
		Deleted:      bytes.Contains(raw, []byte("<del")),
		Title:        extractTagFast(raw, []byte("<title"), []byte("</title>")),
		Forum:        extractTagFast(raw, []byte("<forum"), []byte("</forum>")),
	}
}

type scanChunkJob struct {
	data    []byte
	offsets [][2]int
	pct     float64
	done    chan []RawTorrent
}

// FastScanTorrentsFromXZ cuts <torrent> offsets via SIMD bytes.Index and parses zero-copy across all CPU cores.
func FastScanTorrentsFromXZ(ctx context.Context, xzPath string, onItem func(rt RawTorrent, pct float64) error) error {
	stream, pctFn, waitFn, openErr := OpenXZStreamWithProgress(ctx, xzPath)
	if openErr != nil {
		return openErr
	}
	defer func() { _ = stream.Close() }()

	workers := max(runtime.NumCPU(), 2)
	jobs := make(chan scanChunkJob, workers*2)
	ordered := make(chan scanChunkJob, workers*2)
	for range workers {
		go func() {
			for j := range jobs {
				res := make([]RawTorrent, len(j.offsets))
				for i, off := range j.offsets {
					res[i] = parseFastTorrentBlock(j.data[off[0]:off[1]])
				}
				j.done <- res
			}
		}()
	}

	consErrCh := make(chan error, 1)
	go func() {
		for j := range ordered {
			for _, rt := range <-j.done {
				if err := onItem(rt, j.pct); err != nil {
					select {
					case consErrCh <- err:
					default:
					}
					return
				}
			}
		}
		consErrCh <- nil
	}()

	openTag, closeTag := []byte("<torrent "), []byte("</torrent>")
	buf := make([]byte, 16*1024*1024)
	carry := 0

	for ctx.Err() == nil {
		if carry >= len(buf) {
			bigger := make([]byte, len(buf)*2)
			copy(bigger, buf[:carry])
			buf = bigger
		}
		n, rErr := stream.Read(buf[carry:])
		end := carry + n
		pos := 0
		offsets := make([][2]int, 0, 2048)
		for {
			s := bytes.Index(buf[pos:end], openTag)
			if s < 0 {
				if end-pos > 16 {
					pos = end - 16
				}
				break
			}
			s += pos
			e := bytes.Index(buf[s:end], closeTag)
			if e < 0 {
				pos = s
				break
			}
			offsets = append(offsets, [2]int{s, s + e + len(closeTag)})
			pos = s + e + len(closeTag)
		}
		if len(offsets) > 0 {
			chunkCopy := append([]byte(nil), buf[:pos]...)
			j := scanChunkJob{data: chunkCopy, offsets: offsets, pct: pctFn(), done: make(chan []RawTorrent, 1)}
			select {
			case err := <-consErrCh:
				close(jobs)
				close(ordered)
				return err
			case jobs <- j:
				ordered <- j
			case <-ctx.Done():
				close(jobs)
				close(ordered)
				return ctx.Err()
			}
		}
		carry = copy(buf, buf[pos:end])
		if rErr != nil {
			if rErr == io.EOF {
				break
			}
			close(jobs)
			close(ordered)
			return fmt.Errorf("read stream: %w", rErr)
		}
	}
	close(jobs)
	close(ordered)
	if cErr := <-consErrCh; cErr != nil {
		return cErr
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return waitFn()
}
