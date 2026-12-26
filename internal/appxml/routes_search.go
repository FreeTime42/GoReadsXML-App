package appxml

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

var levelCountsCache = struct {
	mu    sync.RWMutex
	items map[string]map[string]int
}{items: make(map[string]map[string]int, 32)}

func getCachedLevelCounts(root, q, rawPath string) (map[string]int, int64) {
	key := strings.ToLower(strings.TrimSpace(q)) + "|" + strings.TrimSpace(rawPath)
	levelCountsCache.mu.RLock()
	cached, ok := levelCountsCache.items[key]
	levelCountsCache.mu.RUnlock()
	if ok {
		return cached, 0
	}
	var levelScopes []string
	if rawPath != "" {
		levelScopes = []string{rawPath}
	}
	_, counts, ms, _ := SearchInXMLBase(root, q, levelScopes, 0)
	levelCountsCache.mu.Lock()
	if len(levelCountsCache.items) >= 32 {
		clear(levelCountsCache.items)
	}
	levelCountsCache.items[key] = counts
	levelCountsCache.mu.Unlock()
	return counts, ms
}

func (s *Server) registerSearchRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/xml/search", s.handleXMLSearch)
	mux.HandleFunc("GET /api/xml/item", s.handleXMLItemCard)
	mux.HandleFunc("GET /api/search/history", s.handleSearchHistoryGet)
	mux.HandleFunc("POST /api/search/history", s.handleSearchHistoryPost)
}

func (s *Server) handleXMLSearch(w http.ResponseWriter, r *http.Request) {
	root := resolveProjectRoot()
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	rawPath := strings.TrimSpace(r.URL.Query().Get("path"))
	var path []string
	for _, seg := range strings.Split(rawPath, ">") {
		if tr := strings.TrimSpace(seg); tr != "" {
			path = append(path, tr)
		}
	}
	var scopes []string
	for _, sc := range r.URL.Query()["scope"] {
		if tr := strings.TrimSpace(sc); tr != "" {
			scopes = append(scopes, tr)
		}
	}
	hasExplicitScope := len(scopes) > 0
	if !hasExplicitScope && rawPath != "" {
		scopes = []string{rawPath}
	}
	sortBy := strings.TrimSpace(r.URL.Query().Get("sort"))
	srcFilter := strings.TrimSpace(r.URL.Query().Get("src"))
	st := GetXMLIndexStatus(root)
	cats := GetCategorySummary(root, path)
	hits, branchCounts, ms, src := SearchInXMLBase(root, q, scopes, 500, sortBy)
	if hasExplicitScope && q != "" {
		lvlCounts, ms2 := getCachedLevelCounts(root, q, rawPath)
		branchCounts = lvlCounts
		ms += ms2
	}
	var bothCnt, forumCnt, xmlCnt int
	for _, h := range hits {
		switch h.Source {
		case "both":
			bothCnt++
		case "forum":
			forumCnt++
		default:
			xmlCnt++
		}
	}
	if srcFilter != "" && srcFilter != "all" {
		filtered := make([]SearchHitRow, 0, len(hits))
		for _, h := range hits {
			switch srcFilter {
			case "archive":
				if h.Source == "xml" || h.Source == "both" {
					filtered = append(filtered, h)
				}
			case "forum":
				if h.Source == "forum" || h.Source == "both" {
					filtered = append(filtered, h)
				}
			}
		}
		hits = filtered
	}
	if hits == nil {
		hits = []SearchHitRow{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"total": st.Total, "nodes": cats, "branch_counts": branchCounts,
		"res": map[string]any{
			"rows": hits, "ms": ms, "source": src,
			"counts": map[string]int{"both": bothCnt, "forum": forumCnt, "xml": xmlCnt},
		},
	})
}

func (s *Server) handleXMLItemCard(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimSpace(r.URL.Query().Get("id"))
	if key == "" {
		key = strings.TrimSpace(r.URL.Query().Get("hash"))
	}
	card, err := ReadTorrentInfoCard(r.Context(), resolveProjectRoot(), key, r.URL.Query().Get("forum"))
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, card)
}

func (s *Server) handleSearchHistoryGet(w http.ResponseWriter, _ *http.Request) {
	raw, err := os.ReadFile(filepath.Join(resolveProjectRoot(), "local_data", "data", "search_history.json")) // #nosec G304
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"items": []string{}})
		return
	}
	var payload struct {
		Items []string `json:"items"`
	}
	_ = json.Unmarshal(raw, &payload)
	writeJSON(w, http.StatusOK, payload)
}

func (s *Server) handleSearchHistoryPost(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Items []string `json:"items"`
	}
	_ = json.NewDecoder(r.Body).Decode(&payload)
	if len(payload.Items) > 30 {
		payload.Items = payload.Items[:30]
	}
	p := filepath.Join(resolveProjectRoot(), "local_data", "data", "search_history.json")
	_ = os.MkdirAll(filepath.Dir(p), 0o750)
	out, _ := json.Marshal(payload)
	_ = os.WriteFile(p, out, 0o600)
	writeJSON(w, http.StatusOK, map[string]string{"status": "saved"})
}
