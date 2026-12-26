package appxml

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"time"
)

var idxState = struct {
	mu         sync.RWMutex
	running    bool
	stopping   bool
	paused     bool
	mode       string
	cacheBytes int64
	workStart  time.Time
	workAccum  time.Duration
	lastDur    string
	pct        float64
	msg        string
	errStr     string
	cancel     context.CancelFunc
}{}

func removeDirFastAsync(dir string) {
	if _, err := os.Stat(dir); err != nil {
		return
	}
	trash := fmt.Sprintf("%s_trash_%d", dir, time.Now().UnixNano())
	if os.Rename(dir, trash) == nil {
		go func() { _ = os.RemoveAll(trash) }()
		return
	}
	_ = os.RemoveAll(dir)
}

// StopXMLIndexBuild cancels the active or background index build process.
func StopXMLIndexBuild() {
	idxState.mu.Lock()
	if idxState.running && !idxState.stopping {
		idxState.stopping = true
		idxState.paused = false
		idxState.msg = "Остановка сканирования..."
		if idxState.cancel != nil {
			idxState.cancel()
		}
	}
	idxState.mu.Unlock()
}

func currentPureWorkDurLocked() time.Duration {
	d := idxState.workAccum
	if idxState.running && !idxState.paused && !idxState.workStart.IsZero() {
		d += time.Since(idxState.workStart)
	}
	return d
}

// GetXMLIndexStatus returns the current status of the indexed database, RAM cache, and pure work duration.
func GetXMLIndexStatus(rootDir string) IndexStatus {
	idxState.mu.RLock()
	pureSec := int(currentPureWorkDurLocked().Seconds())
	st := IndexStatus{
		Running: idxState.running, Paused: idxState.paused, Mode: idxState.mode,
		CacheMB: float64(int(float64(idxState.cacheBytes)*10/1048576.0)) / 10.0,
		LastDur: idxState.lastDur, WorkSec: pureSec, Percent: idxState.pct, Message: idxState.msg, Error: idxState.errStr,
	}
	idxState.mu.RUnlock()

	if p, ok := loadCatsTreePayload(rootDir); ok {
		st.Ready = p.Total > 0
		st.Total = p.Total
		st.SlicesCount = len(p.Branches)
		st.UpdatedAt = p.UpdatedAt
		_, sliceBytes, _ := GetSearchSlicesStats(rootDir)
		st.SizeMB = float64(int(float64(sliceBytes)*10/1048576.0)) / 10.0
	}
	return st
}

// ResetXMLIndex removes generated index files and releases memory.
func ResetXMLIndex(rootDir string) error {
	idxState.mu.Lock()
	if idxState.running {
		idxState.mu.Unlock()
		return fmt.Errorf("сканирование уже выполняется")
	}
	idxState.pct, idxState.msg, idxState.errStr, idxState.lastDur, idxState.workAccum = 0, "", "", "", 0
	idxState.mu.Unlock()

	removeDirFastAsync(filepath.Join(rootDir, "local_data", "xml", "slices"))
	_ = os.RemoveAll(filepath.Join(rootDir, "local_data", "xml", "full_index.tsv"))
	_ = os.Remove(catsTreePath(rootDir))
	debug.FreeOSMemory()
	return nil
}

// StartXMLIndexBuild promotes background RAM warmup to disk or starts a fresh active index build.
func StartXMLIndexBuild(ctx context.Context, rootDir string) error {
	if PromoteIndexWarmupToDisk() {
		return nil
	}
	arc := InspectPrimaryArchive(rootDir)
	if !arc.Ready {
		return fmt.Errorf("архив .xml.xz не готов")
	}
	jobCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	idxState.mu.Lock()
	if idxState.running {
		idxState.mu.Unlock()
		cancel()
		return fmt.Errorf("сканирование уже запущено")
	}
	warmupActive.Store(true)
	warmupResumeCh = make(chan struct{})
	idxState.running, idxState.stopping, idxState.paused, idxState.mode = true, false, false, "active"
	idxState.pct, idxState.cacheBytes, idxState.workAccum, idxState.msg, idxState.errStr, idxState.cancel = 0, 0, 0, "Запуск потока...", "", cancel
	idxState.mu.Unlock()

	go runWarmupOrActiveIndexJob(jobCtx, rootDir, filepath.Join(rootDir, filepath.FromSlash(arc.RelPath)))
	return nil
}

type openSliceHandle struct {
	f  *os.File
	bw *bufio.Writer
}

func resolveCachedSliceFile(slicesDir, forum string, cache map[string]string) string {
	if p, ok := cache[forum]; ok {
		return p
	}
	var segs []string
	for _, p := range strings.Split(forum, " - ") {
		if tr := sanitizeSliceName(strings.TrimSpace(p)); tr != "" {
			segs = append(segs, tr)
		}
	}
	if len(segs) == 0 {
		segs = []string{"NoCat"}
	}
	out := filepath.Join(append([]string{slicesDir}, segs...)...) + ".tsv"
	cache[forum] = out
	return out
}

func ensureOpenSliceHandle(handles map[string]*openSliceHandle, outFile string) *openSliceHandle {
	if h := handles[outFile]; h != nil {
		return h
	}
	_ = os.MkdirAll(filepath.Dir(outFile), 0o750)
	f, err := os.OpenFile(outFile, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600) // #nosec G304
	if err != nil {
		return nil
	}
	h := &openSliceHandle{f: f, bw: bufio.NewWriterSize(f, 128*1024)}
	handles[outFile] = h
	return h
}

func closeAllSliceHandles(handles map[string]*openSliceHandle) {
	for _, h := range handles {
		_ = h.bw.Flush()
		_ = h.f.Close()
	}
}

func updateWarmupProgress(pct float64, readCnt, savedCnt int, cacheBytes int64) {
	idxState.mu.Lock()
	idxState.pct, idxState.cacheBytes = pct, cacheBytes
	pureDur := currentPureWorkDurLocked()
	extra := fmt.Sprintf(" | В базе: %d", savedCnt)
	if idxState.mode == "background" {
		extra = fmt.Sprintf(" | Кэш ОЗУ: %d МБ", cacheBytes/1048576)
	}
	idxState.msg = FormatProgressLine(readCnt, pct, pureDur, extra)
	idxState.mu.Unlock()
}

func finalizeIndexJob(ctx context.Context) {
	idxState.mu.Lock()
	wasStopped := idxState.stopping || ctx.Err() != nil
	if idxState.cancel != nil {
		idxState.cancel()
		idxState.cancel = nil
	}
	idxState.running, idxState.stopping, idxState.paused, idxState.cacheBytes = false, false, false, 0
	if wasStopped {
		idxState.msg, idxState.errStr = "Остановлено пользователем", ""
	}
	idxState.mu.Unlock()
	debug.FreeOSMemory()
}

func finishIndexJobWithPureTime(savedCnt, branchesCnt int) {
	idxState.mu.Lock()
	pureStr := formatDurationRU(int(currentPureWorkDurLocked().Seconds()))
	idxState.lastDur = pureStr
	idxState.pct = 100
	idxState.msg = fmt.Sprintf("Готово: %d раздач (%d веток) • %s", savedCnt, branchesCnt, pureStr)
	idxState.mu.Unlock()
}

func setIdxErr(msg string) {
	idxState.mu.Lock()
	idxState.errStr = msg
	idxState.mu.Unlock()
}
