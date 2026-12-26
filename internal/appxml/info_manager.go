package appxml

import (
	"context"
	"fmt"
	"io/fs"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"time"
)

// InfoStatus reports the state of extracted branch archives and background extraction progress.
type InfoStatus struct {
	Ready      bool     `json:"ready"`
	Running    bool     `json:"running"`
	Percent    float64  `json:"percent"`
	Message    string   `json:"message"`
	LastDur    string   `json:"last_dur,omitempty"`
	FilesCount int      `json:"files_count"`
	SizeMB     float64  `json:"size_mb"`
	UsedRAMMB  int      `json:"used_ram_mb"`
	ChunkMB    float64  `json:"chunk_mb"`
	Logs       []string `json:"logs,omitempty"`
	Error      string   `json:"error,omitempty"`
}

var infoState = struct {
	mu           sync.RWMutex
	running      bool
	stopping     bool
	pct          float64
	msg          string
	lastDur      string
	errStr       string
	chunkMB      float64
	cachedFiles  int
	cachedSizeMB float64
	cachedAt     time.Time
	cancel       context.CancelFunc
}{}

func invalidateInfoDiskCache() {
	infoState.mu.Lock()
	infoState.cachedAt = time.Time{}
	infoState.mu.Unlock()
}

// StopInfoExtract cancels active branch extraction.
func StopInfoExtract() {
	infoState.mu.Lock()
	if infoState.running && !infoState.stopping {
		infoState.stopping = true
		infoState.msg = "Остановка выгрузки..."
		if infoState.cancel != nil {
			infoState.cancel()
		}
	}
	infoState.mu.Unlock()
}

// GetInfoStatus returns current archive slice count, total size, live RAM usage, console logs, and progress.
func GetInfoStatus(rootDir string) InfoStatus {
	infoState.mu.RLock()
	st := InfoStatus{
		Running: infoState.running, Percent: infoState.pct, Message: infoState.msg,
		LastDur: infoState.lastDur, Error: infoState.errStr, ChunkMB: infoState.chunkMB,
		FilesCount: infoState.cachedFiles, SizeMB: infoState.cachedSizeMB,
		Logs: getXMLConsoleLogs(),
	}
	fresh := !infoState.cachedAt.IsZero() && time.Since(infoState.cachedAt) < 15*time.Second
	infoState.mu.RUnlock()

	if st.Running {
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		st.UsedRAMMB = int(min(ms.HeapInuse/(1024*1024), 65535))
	}

	if !fresh && !st.Running {
		arcDir := filepath.Join(rootDir, "local_data", "xml", "archives")
		var files int
		var totalBytes int64
		_ = filepath.WalkDir(arcDir, func(_ string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.HasSuffix(d.Name(), ".xml.xz") {
				files++
				if info, iErr := d.Info(); iErr == nil {
					totalBytes += info.Size()
				}
			}
			return nil
		})
		szMB := float64(int((float64(totalBytes)/(1024*1024))*10)) / 10
		infoState.mu.Lock()
		infoState.cachedFiles, infoState.cachedSizeMB, infoState.cachedAt = files, szMB, time.Now()
		infoState.mu.Unlock()
		st.FilesCount, st.SizeMB = files, szMB
	}
	st.Ready = st.FilesCount > 0
	return st
}

// ResetInfoArchives removes extracted branch archives from local_data/xml/archives/.
func ResetInfoArchives(rootDir string) error {
	infoState.mu.Lock()
	if infoState.running {
		infoState.mu.Unlock()
		return fmt.Errorf("выгрузка уже выполняется")
	}
	infoState.pct, infoState.msg, infoState.lastDur, infoState.errStr = 0, "", "", ""
	infoState.cachedFiles, infoState.cachedSizeMB, infoState.cachedAt = 0, 0, time.Time{}
	infoState.mu.Unlock()

	invalidateCatsTreeCache()
	removeDirFastAsync(filepath.Join(rootDir, "local_data", "xml", "archives"))
	debug.FreeOSMemory()
	return nil
}

// StartInfoExtract asynchronously extracts selected branches from the primary .xml.xz dump.
func StartInfoExtract(ctx context.Context, rootDir string, targets [][]string, forceChunkMB int) error {
	arc := InspectPrimaryArchive(rootDir)
	if !arc.Ready {
		return fmt.Errorf("исходный архив .xml.xz не найден")
	}
	bgCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	chunkBytes, _ := calcAdaptiveSliceLimits()
	if forceChunkMB > 0 {
		chunkBytes = forceChunkMB * 1024 * 1024
	}
	chMB := float64(int((float64(chunkBytes)/(1024*1024))*10)) / 10

	infoState.mu.Lock()
	if infoState.running {
		infoState.mu.Unlock()
		cancel()
		return fmt.Errorf("выгрузка уже запущена")
	}
	infoState.running, infoState.stopping, infoState.pct, infoState.msg, infoState.errStr, infoState.cancel = true, false, 0, "Запуск выгрузки...", "", cancel
	infoState.chunkMB = chMB
	infoState.mu.Unlock()

	xzPath := filepath.Join(rootDir, filepath.FromSlash(arc.RelPath))
	arcDir := filepath.Join(rootDir, "local_data", "xml", "archives")

	go func() {
		t0 := time.Now()
		defer func() {
			infoState.mu.Lock()
			wasStopped := infoState.stopping || bgCtx.Err() != nil
			if infoState.cancel != nil {
				infoState.cancel()
				infoState.cancel = nil
			}
			infoState.running, infoState.stopping, infoState.cachedAt = false, false, time.Time{}
			if wasStopped {
				infoState.msg, infoState.errStr = "Выгрузка остановлена", ""
			}
			infoState.mu.Unlock()
			invalidateCatsTreeCache()
			debug.FreeOSMemory()
		}()
		saved, err := ExtractSlicesFromXZ(bgCtx, xzPath, arcDir, targets, forceChunkMB, func(pct float64, msg string) {
			infoState.mu.Lock()
			infoState.pct, infoState.msg = pct, msg
			infoState.mu.Unlock()
		})
		if err != nil {
			infoState.mu.Lock()
			if !infoState.stopping && bgCtx.Err() == nil {
				infoState.errStr = err.Error()
			}
			infoState.mu.Unlock()
			return
		}
		durStr := formatDurationRU(int(time.Since(t0).Seconds()))
		infoState.mu.Lock()
		infoState.pct, infoState.lastDur, infoState.msg = 100, durStr, fmt.Sprintf("Готово: %d раздач (%s)", saved, durStr)
		infoState.mu.Unlock()
		invalidateInfoDiskCache()
		invalidateCatsTreeCache()
	}()
	return nil
}
