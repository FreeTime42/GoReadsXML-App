package appxml

import (
	"context"
	"encoding/json"
	"io/fs"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

type imgCacheStatusPayload struct {
	Ready     bool    `json:"ready"`
	Folders   int     `json:"folders"`
	Files     int     `json:"files"`
	SizeMB    float64 `json:"size_mb"`
	UpdatedAt string  `json:"updated_at"`
}

func scanImgCacheStats(rootDir string) imgCacheStatusPayload {
	dir := filepath.Join(rootDir, "local_data", "img_cache")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return imgCacheStatusPayload{}
	}
	var folders, files int
	var totalBytes int64
	var latest time.Time
	for _, ent := range entries {
		if ent.IsDir() {
			folders++
		}
	}
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() {
			return nil
		}
		files++
		if info, infErr := d.Info(); infErr == nil {
			totalBytes += info.Size()
			if info.ModTime().After(latest) {
				latest = info.ModTime()
			}
		}
		return nil
	})
	upd := "-"
	if !latest.IsZero() {
		upd = latest.Format("02.01.2006 15:04")
	}
	mb := math.Round((float64(totalBytes)/(1024*1024))*10) / 10
	return imgCacheStatusPayload{
		Ready:     folders > 0 || files > 0,
		Folders:   folders,
		Files:     files,
		SizeMB:    mb,
		UpdatedAt: upd,
	}
}

func (s *Server) registerImgCacheRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/imgcache/status", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(scanImgCacheStats(resolveProjectRoot()))
	})
	mux.HandleFunc("POST /api/imgcache/open", func(w http.ResponseWriter, r *http.Request) {
		dir := filepath.Join(resolveProjectRoot(), "local_data", "img_cache")
		if abs, err := filepath.Abs(dir); err == nil {
			dir = abs
		}
		dir = filepath.Clean(dir)
		_ = os.MkdirAll(dir, 0o750)
		_ = exec.CommandContext(context.WithoutCancel(r.Context()), "explorer.exe", dir).Start()
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
	})
	mux.HandleFunc("POST /api/imgcache/reset", func(w http.ResponseWriter, _ *http.Request) {
		dir := filepath.Join(resolveProjectRoot(), "local_data", "img_cache")
		_ = os.RemoveAll(dir)
		_ = os.MkdirAll(dir, 0o750)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(scanImgCacheStats(resolveProjectRoot()))
	})
}
