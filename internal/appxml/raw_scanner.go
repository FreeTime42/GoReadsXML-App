package appxml

import (
	"bytes"
	"context"
	"fmt"
	"io"
)

// FastScanRawBlocksFromXZ streams full <torrent> XML blocks using SIMD bytes.Index without line-by-line scanning.
func FastScanRawBlocksFromXZ(ctx context.Context, xzPath string, onItem func(rt RawTorrent, rawBlock []byte, pct float64) error) error {
	stream, pctFn, waitFn, openErr := OpenXZStreamWithProgress(ctx, xzPath)
	if openErr != nil {
		return openErr
	}
	defer func() { _ = stream.Close() }()

	openTag, closeTag := []byte("<torrent "), []byte("</torrent>")
	buf := make([]byte, 8*1024*1024)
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
		pct := pctFn()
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
			raw := buf[s : s+e+len(closeTag)]
			if cbErr := onItem(parseFastTorrentBlock(raw), raw, pct); cbErr != nil {
				return cbErr
			}
			pos = s + e + len(closeTag)
		}
		carry = copy(buf, buf[pos:end])
		if rErr != nil {
			if rErr == io.EOF {
				break
			}
			return fmt.Errorf("read raw xml stream: %w", rErr)
		}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return waitFn()
}
