package appxml

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
)

func (s *Server) registerForumDiffRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/forum/diff/stamp", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if IsForumGrabRunning() || IsForumGrabV2Running() {
			_ = json.NewEncoder(w).Encode(map[string]any{"paused": true, "sig": ""})
			return
		}
		sig, _ := forumDiffCombinedSig(resolveProjectRoot())
		_ = json.NewEncoder(w).Encode(map[string]any{"paused": false, "sig": sig})
	})
	mux.HandleFunc("GET /api/forum/diff/status", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("force") == "1" {
			forumDiffCache.mu.Lock()
			forumDiffCache.sig = ""
			forumDiffCache.mu.Unlock()
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(computeForumDiffStats(resolveProjectRoot()))
	})
	mux.HandleFunc("POST /api/forum/diff/sync", func(w http.ResponseWriter, _ *http.Request) {
		root := resolveProjectRoot()
		forumDiffCache.mu.Lock()
		forumDiffCache.sig = ""
		forumDiffCache.mu.Unlock()
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(computeForumDiffStats(root))
	})
	mux.HandleFunc("POST /api/forum/diff/launch", func(w http.ResponseWriter, r *http.Request) {
		root, _ := filepath.Abs(resolveProjectRoot())
		bin := filepath.Join(root, "bin", "forumgrab2.exe")
		bgCtx := context.WithoutCancel(r.Context())
		if runtime.GOOS == "windows" {
			_ = exec.CommandContext(bgCtx, "taskkill", "/F", "/IM", "forumgrab.exe").Run()
			_ = exec.CommandContext(bgCtx, "taskkill", "/F", "/IM", "forumgrab2.exe").Run()
			cmd := exec.CommandContext(bgCtx, "cmd.exe")
			cmd.Dir = root
			cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `cmd.exe /c start "GoReadsXML Cards" "` + bin + `"`}
			_ = cmd.Start()
		} else {
			cmd := exec.CommandContext(bgCtx, bin) // #nosec G204
			cmd.Dir = root
			_ = cmd.Start()
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
	})
	mux.HandleFunc("POST /api/forum/diff/open", func(w http.ResponseWriter, r *http.Request) {
		root, _ := filepath.Abs(resolveProjectRoot())
		dir := forumDiffRootDir(root)
		_ = os.MkdirAll(forumDiffDBDir(root), 0o750)
		_ = os.MkdirAll(forumDiffRawDir(root), 0o750)
		_ = exec.CommandContext(context.WithoutCancel(r.Context()), "explorer.exe", dir).Start()
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
	})
}
