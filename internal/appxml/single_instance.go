package appxml

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

type instanceCrown struct {
	PID       int    `json:"pid"`
	Addr      string `json:"addr"`
	StartedAt string `json:"started_at"`
}

func crownFilePath(rootDir string) string {
	return filepath.Join(rootDir, "local_data", "appxml.instance.json")
}

// claimSingleInstanceCrown asks any previous appxml.exe instance to hand over control and exit cleanly.
func claimSingleInstanceCrown(ctx context.Context, rootDir, newAddr string) {
	path := crownFilePath(rootDir)
	_ = os.MkdirAll(filepath.Dir(path), 0o750)
	if raw, err := os.ReadFile(path); err == nil {
		var prev instanceCrown
		if json.Unmarshal(raw, &prev) == nil && prev.PID > 0 && prev.PID != os.Getpid() && prev.Addr != "" {
			reqCtx, cancel := context.WithTimeout(ctx, 600*time.Millisecond)
			req, rErr := http.NewRequestWithContext(reqCtx, http.MethodPost, "http://"+prev.Addr+"/api/shutdown", nil)
			if rErr == nil {
				if resp, dErr := http.DefaultClient.Do(req); dErr == nil {
					_ = resp.Body.Close()
				}
			}
			cancel()
			time.Sleep(150 * time.Millisecond)
		}
	}
	cur := instanceCrown{PID: os.Getpid(), Addr: newAddr, StartedAt: time.Now().Format("02.01.2006 15:04:05")}
	if data, err := json.MarshalIndent(cur, "", "  "); err == nil {
		_ = os.WriteFile(path, data, 0o600)
	}
}

// releaseSingleInstanceCrown removes the instance marker if it belongs to the current PID.
func releaseSingleInstanceCrown(rootDir string) {
	path := crownFilePath(rootDir)
	raw, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var cur instanceCrown
	if json.Unmarshal(raw, &cur) == nil && cur.PID == os.Getpid() {
		_ = os.Remove(path)
	}
}
