package appxml

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var xmlConsoleLog = struct {
	mu    sync.Mutex
	lines []string
}{}

func appendXMLConsoleLog(level, msg string) {
	line := fmt.Sprintf("[%s] [%s] %s", time.Now().Format("15:04:05"), level, msg)
	xmlConsoleLog.mu.Lock()
	xmlConsoleLog.lines = append(xmlConsoleLog.lines, line)
	if len(xmlConsoleLog.lines) > 250 {
		xmlConsoleLog.lines = append([]string(nil), xmlConsoleLog.lines[len(xmlConsoleLog.lines)-250:]...)
	}
	xmlConsoleLog.mu.Unlock()
}

func getXMLConsoleLogs() []string {
	xmlConsoleLog.mu.Lock()
	out := append([]string(nil), xmlConsoleLog.lines...)
	xmlConsoleLog.mu.Unlock()
	return out
}

func matchesTargetBranch(forumParts []string, targets [][]string) bool {
	if len(targets) == 0 {
		return true
	}
	for _, tp := range targets {
		if len(tp) == 0 {
			continue
		}
		exactOnly := tp[len(tp)-1] == "__root__"
		base := tp
		if exactOnly {
			base = tp[:len(tp)-1]
		}
		if len(base) == 0 || len(forumParts) < len(base) || (exactOnly && len(forumParts) != len(base)) {
			continue
		}
		ok := true
		for i := range base {
			if !strings.EqualFold(sanitizeSliceName(strings.TrimSpace(forumParts[i])), sanitizeSliceName(strings.TrimSpace(base[i]))) {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}

// ExtractSlicesFromXZ extracts branches with per-file fault tolerance and logs errors without aborting the run.
func ExtractSlicesFromXZ(ctx context.Context, xzPath, arcDir string, targets [][]string, forceChunkMB int, onProg func(pct float64, msg string)) (int, error) {
	branchFlushThreshold, heapLim := calcAdaptiveSliceLimits()
	modeLabel := "авто"
	if forceChunkMB > 0 {
		branchFlushThreshold = forceChunkMB * 1024 * 1024
		modeLabel = "ручной"
	}
	prevLimit := debug.SetMemoryLimit(heapLim)
	defer debug.SetMemoryLimit(prevLimit)

	kind, binPath, bErr := resolveXZPackerBin()
	if bErr != nil {
		appendXMLConsoleLog("ERR", bErr.Error())
		return 0, bErr
	}
	appendXMLConsoleLog("INFO", fmt.Sprintf("Старт выгрузки (упаковщик: %s, нарезка: %d МБ [%s], лимит кучи: %d МБ)", kind, branchFlushThreshold/(1024*1024), modeLabel, heapLim/(1024*1024)))
	if len(targets) == 0 {
		removeDirFastAsync(arcDir)
	}
	_ = os.MkdirAll(arcDir, 0o750)

	chunkCh := make(chan memTailJob, max(runtime.NumCPU(), 2))
	var packWg sync.WaitGroup
	var fileLocks sync.Map
	var packedBytes atomic.Int64
	var writtenFiles sync.Map
	var skippedCnt atomic.Int64
	for range min(max(runtime.NumCPU(), 2), 6) {
		packWg.Add(1)
		go func() {
			defer packWg.Done()
			for job := range chunkCh {
				muVal, _ := fileLocks.LoadOrStore(job.outPath, &sync.Mutex{})
				mu := muVal.(*sync.Mutex)
				mu.Lock()
				w, wErr := appendMemChunkToXZ(ctx, kind, binPath, job.data, job.outPath)
				if wErr == nil {
					packedBytes.Add(w)
					writtenFiles.Store(job.outPath, true)
				} else if ctx.Err() == nil {
					skippedCnt.Add(1)
					_ = os.Remove(winLongPath(job.outPath))
					appendXMLConsoleLog("WARN", fmt.Sprintf("Пропуск порции %s: %v", filepath.Base(job.outPath), wErr))
				}
				job.data = nil
				mu.Unlock()
			}
		}()
	}

	buffers := make(map[string]*bytes.Buffer, 1500)
	branchHits := make(map[string]int, 1500)
	routeCache := make(map[string]string, 2500)
	t0, lastTick, scanned, saved := time.Now(), time.Now(), 0, 0

	err := FastScanRawBlocksFromXZ(ctx, xzPath, func(rt RawTorrent, rawBlock []byte, pct float64) error {
		scanned++
		now := time.Now()
		if now.Sub(lastTick) >= 350*time.Millisecond && onProg != nil {
			lastTick = now
			mb := float64(packedBytes.Load()) / (1024 * 1024)
			onProg(pct*0.85, fmt.Sprintf("%.1f%% | %.1f МБ | Прошло: %s | Записей: %d", pct*0.85, mb, formatDurationRU(int(now.Sub(t0).Seconds())), saved))
		}
		if rt.Deleted || rt.Forum == "" {
			return nil
		}
		outPath, seen := routeCache[rt.Forum]
		if !seen {
			var parts []string
			for _, p := range strings.Split(rt.Forum, " - ") {
				if tr := stripCDATA(p); tr != "" {
					parts = append(parts, sanitizeSliceName(tr))
				}
			}
			if len(parts) > 0 && matchesTargetBranch(parts, targets) {
				outPath = filepath.Join(append(append([]string{arcDir}, parts[:len(parts)-1]...), parts[len(parts)-1]+".xml.xz")...)
			}
			routeCache[rt.Forum] = outPath
		}
		if outPath == "" {
			return nil
		}
		b := buffers[outPath]
		if b == nil {
			if _, already := writtenFiles.Load(outPath); !already {
				_ = os.Remove(winLongPath(outPath))
			}
			b = new(bytes.Buffer)
			buffers[outPath] = b
		}
		_, _ = b.Write(rawBlock)
		saved++
		branchHits[outPath]++

		if branchHits[outPath]%10 == 0 && b.Len() >= branchFlushThreshold {
			chunk := append([]byte(nil), b.Bytes()...)
			delete(buffers, outPath)
			select {
			case chunkCh <- memTailJob{outPath: outPath, data: chunk}:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return nil
	})
	close(chunkCh)
	packWg.Wait()

	var tails []memTailJob
	for outPath, buf := range buffers {
		if buf != nil && buf.Len() > 0 {
			tails = append(tails, memTailJob{outPath: outPath, data: append([]byte(nil), buf.Bytes()...)})
		}
	}
	clear(buffers)
	if err != nil {
		appendXMLConsoleLog("ERR", "Остановка чтения: "+err.Error())
		return saved, err
	}
	appendXMLConsoleLog("INFO", fmt.Sprintf("Чтение завершено (%d записей), финализация %d веток...", saved, len(tails)))
	packErr := packMemTailsPool(ctx, tails, &packedBytes, func(done, total int) {
		p := 85.0 + (float64(done)/float64(max(total, 1)))*15.0
		mb := float64(packedBytes.Load()) / (1024 * 1024)
		if onProg != nil {
			onProg(p, fmt.Sprintf("Сжатие: %d / %d • %.1f МБ • %s", done, total, mb, formatDurationRU(int(time.Since(t0).Seconds()))))
		}
	})
	if packErr != nil && ctx.Err() == nil {
		skippedCnt.Add(1)
		appendXMLConsoleLog("WARN", "Ошибка при упаковке хвоста: "+packErr.Error())
	} else if ctx.Err() != nil {
		return saved, ctx.Err()
	}
	badCnt := 0
	writtenFiles.Range(func(k, _ any) bool {
		if p := k.(string); !verifyXZFileIntegrity(p) {
			badCnt++
			_ = os.Remove(winLongPath(p))
			appendXMLConsoleLog("WARN", "Удалён битый/недописанный архив: "+filepath.Base(p))
		}
		return true
	})
	debug.FreeOSMemory()
	appendXMLConsoleLog("OK", fmt.Sprintf("Завершено за %s | Записей: %d | Пропущено/битых: %d", formatDurationRU(int(time.Since(t0).Seconds())), saved, int(skippedCnt.Load())+badCnt))
	return saved, nil
}
