package appxml

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync/atomic"
	"time"
)

const maxRAMWarmupBytes = 1024 * 1024 * 1024

var warmupResumeCh = make(chan struct{})
var warmupActive atomic.Bool

// StartBackgroundIndexWarmup starts background RAM caching of the primary .xml.xz dump on app startup.
func StartBackgroundIndexWarmup(ctx context.Context, rootDir string) {
	arc := InspectPrimaryArchive(rootDir)
	if !arc.Ready {
		return
	}
	if p, ok := loadCatsTreePayload(rootDir); ok && p.Total > 0 {
		return
	}
	jobCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	idxState.mu.Lock()
	if idxState.running {
		idxState.mu.Unlock()
		cancel()
		return
	}
	warmupActive.Store(false)
	warmupResumeCh = make(chan struct{})
	idxState.running, idxState.stopping, idxState.paused, idxState.mode = true, false, false, "background"
	idxState.pct, idxState.cacheBytes, idxState.workAccum, idxState.msg, idxState.errStr, idxState.cancel = 0, 0, 0, "Фоновый кэш ОЗУ...", "", cancel
	idxState.mu.Unlock()

	go runWarmupOrActiveIndexJob(jobCtx, rootDir, filepath.Join(rootDir, filepath.FromSlash(arc.RelPath)))
}

// PromoteIndexWarmupToDisk switches an active background warmup into foreground disk-write mode.
func PromoteIndexWarmupToDisk() bool {
	idxState.mu.Lock()
	defer idxState.mu.Unlock()
	if !idxState.running || idxState.mode == "active" {
		return false
	}
	idxState.mode = "active"
	if idxState.paused {
		idxState.paused = false
		idxState.workStart = time.Now()
		close(warmupResumeCh)
	}
	warmupActive.Store(true)
	return true
}

func flushWarmupCacheToDisk(cacheBufs map[string]*bytes.Buffer, handles map[string]*openSliceHandle) {
	for outFile, b := range cacheBufs {
		if b == nil || b.Len() == 0 {
			continue
		}
		h := ensureOpenSliceHandle(handles, outFile)
		if h != nil {
			_, _ = h.bw.Write(b.Bytes())
		}
		b.Reset()
	}
	clear(cacheBufs)
}

func waitWarmupPauseIfNeeded(ctx context.Context, cacheBytes int64) error {
	if warmupActive.Load() || cacheBytes < maxRAMWarmupBytes {
		return nil
	}
	idxState.mu.Lock()
	if !warmupActive.Load() && !idxState.paused {
		idxState.paused = true
		idxState.workAccum += time.Since(idxState.workStart)
		idxState.msg = "Пауза: кэш ОЗУ 1 ГБ (нажмите для записи)"
	}
	ch := warmupResumeCh
	idxState.mu.Unlock()
	select {
	case <-ch:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func runWarmupOrActiveIndexJob(ctx context.Context, rootDir, xzPath string) {
	prevLimit := debug.SetMemoryLimit(1350 << 20)
	defer debug.SetMemoryLimit(prevLimit)
	defer finalizeIndexJob(ctx)

	xmlDir := filepath.Join(rootDir, "local_data", "xml")
	slicesDir := filepath.Join(xmlDir, "slices")
	cacheBufs := make(map[string]*bytes.Buffer, 2500)
	handles := make(map[string]*openSliceHandle, 2500)
	pathCache := make(map[string]string, 2500)
	counts := make(map[string]int, 2500)
	forumIDs := make(map[string]string, 2500)
	defer closeAllSliceHandles(handles)

	idxState.mu.Lock()
	idxState.workStart = time.Now()
	idxState.mu.Unlock()

	var cacheBytes int64
	flushed, lastTick, readCnt, savedCnt := false, time.Now(), 0, 0
	scanErr := FastScanRawBlocksFromXZ(ctx, xzPath, func(rt RawTorrent, rawBlock []byte, pct float64) error {
		readCnt++
		if err := waitWarmupPauseIfNeeded(ctx, cacheBytes); err != nil {
			return err
		}
		if warmupActive.Load() && !flushed {
			removeDirFastAsync(slicesDir)
			_ = os.Remove(filepath.Join(xmlDir, "full_index.tsv"))
			_ = os.MkdirAll(slicesDir, 0o750)
			flushWarmupCacheToDisk(cacheBufs, handles)
			cacheBytes = 0
			flushed = true
		}
		if time.Since(lastTick) >= 350*time.Millisecond {
			lastTick = time.Now()
			updateWarmupProgress(pct, readCnt, savedCnt, cacheBytes)
		}
		if rt.Deleted || rt.Title == "" || strings.HasPrefix(rt.Title, "[УДАЛЕНО]") || rt.Hash == "" {
			return nil
		}
		forum := strings.TrimSpace(strings.ReplaceAll(rt.Forum, "\t", " "))
		if forum == "" {
			forum = "NoCat"
		}
		outFile := resolveCachedSliceFile(slicesDir, forum, pathCache)
		title := strings.TrimSpace(strings.ReplaceAll(rt.Title, "\t", " "))
		topicID := strings.TrimSpace(strings.ReplaceAll(rt.ID, "\t", " "))
		if !flushed {
			b := cacheBufs[outFile]
			if b == nil {
				b = new(bytes.Buffer)
				cacheBufs[outFile] = b
			}
			before := b.Len()
			_, _ = fmt.Fprintf(b, "%s\t%s\t%d\t%s\t%s\n", title, forum, rt.SizeBytes, rt.Hash, topicID)
			cacheBytes += int64(b.Len() - before)
		} else {
			h := ensureOpenSliceHandle(handles, outFile)
			if h != nil {
				_, _ = fmt.Fprintf(h.bw, "%s\t%s\t%d\t%s\t%s\n", title, forum, rt.SizeBytes, rt.Hash, topicID)
			}
		}
		if forumIDs[forum] == "" {
			if fid := extractForumIDFromRawBlock(rawBlock); fid != "" {
				forumIDs[forum] = fid
			}
		}
		counts[forum]++
		savedCnt++
		return nil
	})
	if scanErr != nil {
		setIdxErr(scanErr.Error())
		return
	}
	if !warmupActive.Load() {
		idxState.mu.Lock()
		idxState.paused = true
		idxState.workAccum += time.Since(idxState.workStart)
		idxState.pct = 100
		idxState.msg = fmt.Sprintf("Кэш готов (100%%): %d раздач — нажмите для записи", savedCnt)
		ch := warmupResumeCh
		idxState.mu.Unlock()
		select {
		case <-ch:
		case <-ctx.Done():
			return
		}
		removeDirFastAsync(slicesDir)
		_ = os.Remove(filepath.Join(xmlDir, "full_index.tsv"))
		_ = os.MkdirAll(slicesDir, 0o750)
		flushWarmupCacheToDisk(cacheBufs, handles)
	}
	writeCatsTreeFromCounts(xmlDir, filepath.Base(xzPath), savedCnt, counts, forumIDs)
	finishIndexJobWithPureTime(savedCnt, len(counts))
}
