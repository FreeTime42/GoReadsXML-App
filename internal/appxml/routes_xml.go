package appxml

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func resolveProjectRoot() string {
	if wd, err := os.Getwd(); err == nil {
		if _, stErr := os.Stat(filepath.Join(wd, "go.mod")); stErr == nil {
			return wd
		}
		parent := filepath.Dir(wd)
		if _, stErr := os.Stat(filepath.Join(parent, "go.mod")); stErr == nil {
			return parent
		}
		return wd
	}
	return "."
}

func (s *Server) registerXMLRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/xml/archive", s.handleXMLArchive)
	mux.HandleFunc("POST /api/xml/archive/open", s.handleXMLArchiveOpen)
	mux.HandleFunc("GET /api/xml/index", s.handleXMLIndex)
	mux.HandleFunc("POST /api/xml/scan", s.handleXMLScan)
	mux.HandleFunc("POST /api/xml/stop", s.handleXMLStop)
	mux.HandleFunc("POST /api/xml/reset", s.handleXMLReset)
	mux.HandleFunc("GET /api/xml/info", s.handleXMLInfoStatus)
	mux.HandleFunc("POST /api/xml/info/extract", s.handleXMLInfoExtract)
	mux.HandleFunc("POST /api/xml/info/stop", s.handleXMLInfoStop)
	mux.HandleFunc("POST /api/xml/info/reset", s.handleXMLInfoReset)
}

func (s *Server) handleXMLArchive(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, InspectPrimaryArchive(resolveProjectRoot()))
}

func (s *Server) handleXMLArchiveOpen(w http.ResponseWriter, r *http.Request) {
	target := r.URL.Query().Get("target")
	if err := OpenLocalTargetFolder(r.Context(), resolveProjectRoot(), target); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "opened"})
}

func (s *Server) handleXMLIndex(w http.ResponseWriter, r *http.Request) {
	root := resolveProjectRoot()
	var pathSegs []string
	if raw := strings.TrimSpace(r.URL.Query().Get("path")); raw != "" {
		for _, seg := range strings.Split(raw, "|") {
			if tr := strings.TrimSpace(seg); tr != "" {
				pathSegs = append(pathSegs, tr)
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":     GetXMLIndexStatus(root),
		"categories": GetCategorySummary(root, pathSegs),
		"path":       pathSegs,
	})
}

func (s *Server) handleXMLScan(w http.ResponseWriter, r *http.Request) {
	if err := StartXMLIndexBuild(r.Context(), resolveProjectRoot()); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "started"})
}

func (s *Server) handleXMLStop(w http.ResponseWriter, _ *http.Request) {
	StopXMLIndexBuild()
	writeJSON(w, http.StatusOK, map[string]string{"status": "stopping"})
}

func (s *Server) handleXMLInfoStop(w http.ResponseWriter, _ *http.Request) {
	StopInfoExtract()
	writeJSON(w, http.StatusOK, map[string]string{"status": "stopping"})
}

func (s *Server) handleXMLReset(w http.ResponseWriter, _ *http.Request) {
	if err := ResetXMLIndex(resolveProjectRoot()); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "reset"})
}

func (s *Server) handleXMLInfoStatus(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, GetInfoStatus(resolveProjectRoot()))
}

func (s *Server) handleXMLInfoExtract(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Targets [][]string `json:"targets"`
		ChunkMB int        `json:"chunk_mb"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	chunkMB := min(max(body.ChunkMB, 0), 50)
	if err := StartInfoExtract(r.Context(), resolveProjectRoot(), body.Targets, chunkMB); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "started"})
}

func (s *Server) handleXMLInfoReset(w http.ResponseWriter, _ *http.Request) {
	if err := ResetInfoArchives(resolveProjectRoot()); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "reset"})
}

func writeJSON(w http.ResponseWriter, code int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(payload)
}
