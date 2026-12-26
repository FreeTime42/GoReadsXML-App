package appxml

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type forumDiffStatsPayload struct {
	Ready      bool   `json:"ready"`
	Orange     int    `json:"orange"`
	Blue       int    `json:"blue"`
	Packed     int    `json:"packed"`
	Errors     int    `json:"errors"`
	UpdatedAt  string `json:"updated_at"`
	ScopeLabel string `json:"scope_label,omitempty"`
}

var forumDiffCache = struct {
	mu   sync.RWMutex
	sig  string
	data forumDiffStatsPayload
}{}

func forumDiffCombinedSig(rootDir string) (string, string) {
	var sb strings.Builder
	var latest time.Time
	if entries, err := os.ReadDir(forumCardsDir(rootDir)); err == nil {
		for _, d := range entries {
			if !d.IsDir() && strings.HasSuffix(strings.ToLower(d.Name()), "_b.jsonl") {
				if info, iErr := d.Info(); iErr == nil {
					fmt.Fprintf(&sb, "%s:%d:%d;", d.Name(), info.Size(), info.ModTime().UnixNano())
					if info.ModTime().After(latest) {
						latest = info.ModTime()
					}
				}
			}
		}
	}
	if sb.Len() == 0 {
		return "", "-"
	}
	if info, err := os.Stat(forumDiffIndexPath(rootDir)); err == nil {
		fmt.Fprintf(&sb, "idx:%d:%d;", info.Size(), info.ModTime().UnixNano())
		if info.ModTime().After(latest) {
			latest = info.ModTime()
		}
	}
	if files, err := filepath.Glob(filepath.Join(forumDiffDBDir(rootDir), "batch_*.jsonl")); err == nil {
		for _, fp := range files {
			if info, iErr := os.Stat(fp); iErr == nil {
				fmt.Fprintf(&sb, "b:%s:%d:%d;", filepath.Base(fp), info.Size(), info.ModTime().UnixNano())
				if info.ModTime().After(latest) {
					latest = info.ModTime()
				}
			}
		}
	}
	if info, err := os.Stat(forumQueuePath(rootDir)); err == nil {
		fmt.Fprintf(&sb, "q:%d:%d;", info.Size(), info.ModTime().UnixNano())
	}
	if entries, err := os.ReadDir(forumDiffRawDir(rootDir)); err == nil && len(entries) > 0 {
		fmt.Fprintf(&sb, "raw:%d;", len(entries))
	}
	upd := "-"
	if !latest.IsZero() {
		upd = latest.Format("02.01.2006 15:04")
	}
	return sb.String(), upd
}

func computeForumDiffStats(rootDir string) forumDiffStatsPayload {
	sig, upd := forumDiffCombinedSig(rootDir)
	if sig == "" {
		return forumDiffStatsPayload{}
	}
	forumDiffCache.mu.RLock()
	if forumDiffCache.sig == sig {
		cached := forumDiffCache.data
		forumDiffCache.mu.RUnlock()
		return cached
	}
	forumDiffCache.mu.RUnlock()

	all, _, _ := getCachedForumCards(rootDir)
	if len(all) == 0 {
		return forumDiffStatsPayload{}
	}
	idx := loadForumDiffIndex(rootDir)
	_ = restoreForumDiffIndexFromBatches(rootDir, idx)
	_ = detectForum4VsSlot6Desync(rootDir, idx, all)
	var packed, errCnt int
	for k, ent := range idx {
		if len(k) == 40 {
			continue
		}
		switch ent.Status {
		case "ok", "closed", "skip":
			packed++
		case "err":
			errCnt++
		}
	}
	scope, _, scopeLbl := loadForumDiffScope(rootDir)
	xmlMap := buildXMLBranchForumIDMap(rootDir)
	seen := make(map[int]bool, len(all))
	var orange, blue int
	for _, r := range resolveUnmatchedForumCards(all, xmlMap) {
		if r.ID <= 0 || seen[r.ID] || strings.TrimSpace(r.Size) == "" || !rowMatchesForumDiffScope(r, scope, xmlMap) {
			continue
		}
		seen[r.ID] = true
		if _, done := idx[strconv.Itoa(r.ID)]; done {
			continue
		}
		if r.Source == "forum" {
			orange++
		} else if r.InfoOld {
			blue++
		}
	}
	res := forumDiffStatsPayload{Ready: true, Orange: orange, Blue: blue, Packed: packed, Errors: errCnt, UpdatedAt: upd, ScopeLabel: scopeLbl}
	forumDiffCache.mu.Lock()
	forumDiffCache.sig = sig
	forumDiffCache.data = res
	forumDiffCache.mu.Unlock()
	return res
}
