package appxml

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// SteamStatus reports the local offline Steam catalog state for Slot 4.
type SteamStatus struct {
	Ready     bool    `json:"ready"`
	Running   bool    `json:"running"`
	Count     int     `json:"count"`
	SizeMB    float64 `json:"size_mb"`
	UpdatedAt string  `json:"updated_at"`
	Error     string  `json:"error,omitempty"`
}

type steamAppItem struct {
	AppID int    `json:"appid"`
	Name  string `json:"name"`
}

type steamCatalogFile struct {
	UpdatedAt string         `json:"updated_at"`
	Count     int            `json:"count"`
	Apps      []steamAppItem `json:"apps"`
}

var (
	reSteamTM      = regexp.MustCompile(`[™®©]`)
	reSteamRoman   = regexp.MustCompile(`\b(ii|iii|iv|v|vi|vii|viii|ix|x)\b`)
	reSteamStrict  = regexp.MustCompile(`[^a-zа-яё0-9]+`)
	steamRomanNums = map[string]string{"ii": "2", "iii": "3", "iv": "4", "v": "5", "vi": "6", "vii": "7", "viii": "8", "ix": "9", "x": "10"}
	steamSyncState = struct {
		mu      sync.RWMutex
		running bool
		errStr  string
	}{}
)

// NormSteamKey normalizes a game title into an alphanumeric lookup key.
func NormSteamKey(s string) string {
	low := reSteamTM.ReplaceAllString(strings.ToLower(strings.TrimSpace(s)), "")
	low = reSteamRoman.ReplaceAllStringFunc(low, func(m string) string { return steamRomanNums[m] })
	return reSteamStrict.ReplaceAllString(low, "")
}

// GetSteamStatus reads metadata of local_data/data/steam_clean.json.
func GetSteamStatus(rootDir string) SteamStatus {
	steamSyncState.mu.RLock()
	st := SteamStatus{Running: steamSyncState.running, Error: steamSyncState.errStr}
	steamSyncState.mu.RUnlock()

	p := filepath.Join(rootDir, "local_data", "data", "steam_clean.json")
	raw, err := os.ReadFile(p) // #nosec G304
	if err != nil {
		return st
	}
	var cat steamCatalogFile
	if json.Unmarshal(raw, &cat) == nil && cat.Count > 0 {
		st.Ready = true
		st.Count = cat.Count
		st.SizeMB = float64(int(float64(len(raw))*10/1048576.0)) / 10.0
		st.UpdatedAt = cat.UpdatedAt
	}
	return st
}

// StartSteamCatalogSync downloads and cleans the Steam AppID list asynchronously.
func StartSteamCatalogSync(ctx context.Context, rootDir string) error {
	steamSyncState.mu.Lock()
	if steamSyncState.running {
		steamSyncState.mu.Unlock()
		return fmt.Errorf("обновление каталога Steam уже идёт")
	}
	steamSyncState.running, steamSyncState.errStr = true, ""
	steamSyncState.mu.Unlock()

	bgCtx := context.WithoutCancel(ctx)
	go func() {
		defer func() {
			steamSyncState.mu.Lock()
			steamSyncState.running = false
			steamSyncState.mu.Unlock()
		}()
		if err := fetchAndSaveSteamCatalog(bgCtx, rootDir); err != nil {
			steamSyncState.mu.Lock()
			steamSyncState.errStr = err.Error()
			steamSyncState.mu.Unlock()
		}
	}()
	return nil
}

func fetchAndSaveSteamCatalog(ctx context.Context, rootDir string) error {
	mirrors := []string{
		"https://raw.githubusercontent.com/jsnli/steamappidlist/master/data/games_appid.json",
		"https://raw.githubusercontent.com/dgibbs64/SteamCMD-AppID-List/main/steamcmd_appid.json",
	}
	var apps []steamAppItem
	for _, u := range mirrors {
		reqCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
		req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, u, nil)
		if err != nil {
			cancel()
			continue
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			cancel()
			continue
		}
		raw, rErr := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		cancel()
		if rErr != nil || resp.StatusCode != http.StatusOK {
			continue
		}
		if parsed := parseSteamCatalogBytes(raw); len(parsed) >= 10000 {
			apps = parsed
			break
		}
	}
	if len(apps) < 10000 {
		return fmt.Errorf("зеркала каталога Steam недоступны")
	}
	seen := make(map[int]struct{}, len(apps))
	clean := make([]steamAppItem, 0, len(apps))
	for _, a := range apps {
		name := strings.Join(strings.Fields(a.Name), " ")
		low := strings.ToLower(name)
		if a.AppID <= 0 || name == "" || strings.Contains(low, "soundtrack") || strings.Contains(low, "dedicated server") || strings.Contains(low, "artbook") {
			continue
		}
		if _, ok := seen[a.AppID]; ok {
			continue
		}
		seen[a.AppID] = struct{}{}
		clean = append(clean, steamAppItem{AppID: a.AppID, Name: name})
	}
	sort.Slice(clean, func(i, j int) bool { return clean[i].AppID < clean[j].AppID })
	out, _ := json.Marshal(steamCatalogFile{UpdatedAt: time.Now().Format("02.01.2006 15:04"), Count: len(clean), Apps: clean})
	dir := filepath.Join(rootDir, "local_data", "data")
	_ = os.MkdirAll(dir, 0o750)
	tmp := filepath.Join(dir, "steam_clean.json.tmp")
	if err := os.WriteFile(tmp, out, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, "steam_clean.json"))
}

func parseSteamCatalogBytes(raw []byte) []steamAppItem {
	var list []steamAppItem
	if json.Unmarshal(raw, &list) == nil && len(list) > 0 {
		return list
	}
	var wrap struct {
		Applist struct {
			Apps []steamAppItem `json:"apps"`
		} `json:"applist"`
		Apps []steamAppItem `json:"apps"`
	}
	if json.Unmarshal(raw, &wrap) == nil {
		if len(wrap.Applist.Apps) > 0 {
			return wrap.Applist.Apps
		}
		return wrap.Apps
	}
	return nil
}
