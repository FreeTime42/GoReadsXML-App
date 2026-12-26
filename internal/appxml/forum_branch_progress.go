package appxml

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type branchGrabProgress struct {
	SavedPages int
	TotalPages int
	CheckedAt  time.Time
}

var branchProgCache = struct {
	mu       sync.RWMutex
	byRel    map[string]branchGrabProgress
	loadedAt time.Time
}{}

func invalidateBranchProgressCache() {
	branchProgCache.mu.Lock()
	branchProgCache.loadedAt = time.Time{}
	branchProgCache.mu.Unlock()
}

func loadBranchProgressMap(rootDir string) map[string]branchGrabProgress {
	branchProgCache.mu.RLock()
	if !branchProgCache.loadedAt.IsZero() && time.Since(branchProgCache.loadedAt) < 5*time.Second && branchProgCache.byRel != nil {
		res := branchProgCache.byRel
		branchProgCache.mu.RUnlock()
		return res
	}
	branchProgCache.mu.RUnlock()

	textRoot := filepath.Join(rootDir, "local_data", "textdata")
	byDir := make(map[string]*branchGrabProgress, 128)
	latestFile := make(map[string]string, 128)

	_ = filepath.WalkDir(textRoot, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(strings.ToLower(d.Name()), ".txt") {
			return nil
		}
		dir := filepath.Dir(p)
		rel, rErr := filepath.Rel(textRoot, dir)
		if rErr != nil || rel == "." {
			return nil
		}
		key := filepath.ToSlash(rel)
		st := byDir[key]
		if st == nil {
			st = &branchGrabProgress{}
			byDir[key] = st
		}
		st.SavedPages++
		if info, iErr := d.Info(); iErr == nil {
			if info.ModTime().After(st.CheckedAt) {
				st.CheckedAt = info.ModTime()
				latestFile[key] = p
			}
		}
		return nil
	})

	res := make(map[string]branchGrabProgress, len(byDir))
	for key, st := range byDir {
		if lp := latestFile[key]; lp != "" {
			if raw, err := os.ReadFile(lp); err == nil {
				_, tot := detectPageNumbers(string(raw))
				if tot > 0 {
					st.TotalPages = tot
				}
			}
		}
		if st.TotalPages < st.SavedPages {
			st.TotalPages = st.SavedPages
		}
		res[key] = *st
	}

	branchProgCache.mu.Lock()
	branchProgCache.byRel = res
	branchProgCache.loadedAt = time.Now()
	branchProgCache.mu.Unlock()
	return res
}
