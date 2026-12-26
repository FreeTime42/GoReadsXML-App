package appxml

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

func (s *Server) registerForumRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/forum/status", s.handleForumStatus)
	mux.HandleFunc("GET /api/forum/downloaded-branches", s.handleForumDownloadedBranches)
	mux.HandleFunc("POST /api/forum/queue", s.handleForumQueue)
	mux.HandleFunc("POST /api/forum/console", s.handleForumConsole)
	mux.HandleFunc("POST /api/forum/build", s.handleForumBuild)
	mux.HandleFunc("POST /api/forum/reset", s.handleForumReset)
	mux.HandleFunc("POST /api/forum/cards/open", s.handleForumCardsOpen)
}

func (s *Server) handleForumStatus(w http.ResponseWriter, _ *http.Request) {
	root := resolveProjectRoot()
	c1Running := IsForumGrabRunning()
	meta := LoadForumSessionMeta(root)
	if !c1Running && meta.PendingSync {
		meta = ReconcileForumSessionMeta(root, false)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"grab":            GetForumGrabStatus(root),
		"db":              GetForumDBStatus(root),
		"console_running": c1Running,
		"queue":           LoadForumAutoQueue(root),
		"meta":            meta,
	})
}

func (s *Server) handleForumQueue(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Targets [][]string `json:"targets"`
		Sort    string     `json:"sort"`
		Order   string     `json:"order"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	items := SaveForumAutoQueue(r.Context(), resolveProjectRoot(), body.Targets, body.Sort, body.Order)
	writeJSON(w, http.StatusOK, map[string]any{
		"count": len(items),
		"items": items,
	})
}

func (s *Server) handleForumConsole(w http.ResponseWriter, r *http.Request) {
	if runtime.GOOS == "windows" {
		_ = exec.CommandContext(context.WithoutCancel(r.Context()), "taskkill", "/F", "/IM", "forumgrab2.exe").Run()
	}
	updateMode := r.URL.Query().Get("mode") == "update"
	if err := LaunchForumGrabBinary(r.Context(), resolveProjectRoot(), updateMode); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "started"})
}

func (s *Server) handleForumBuild(w http.ResponseWriter, _ *http.Request) {
	st, err := BuildGamesForumDB(resolveProjectRoot())
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) handleForumReset(w http.ResponseWriter, _ *http.Request) {
	ResetGamesForumDB(resolveProjectRoot())
	writeJSON(w, http.StatusOK, map[string]string{"status": "reset"})
}

func (s *Server) handleForumCardsOpen(w http.ResponseWriter, r *http.Request) {
	dir := forumCardsDir(resolveProjectRoot())
	if absDir, err := filepath.Abs(dir); err == nil {
		dir = absDir
	}
	_ = os.MkdirAll(dir, 0o750)
	if runtime.GOOS == "windows" {
		bgCtx := context.WithoutCancel(r.Context())
		_ = exec.CommandContext(bgCtx, "explorer.exe", dir).Start() // #nosec G204
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "opened", "path": dir})
}
