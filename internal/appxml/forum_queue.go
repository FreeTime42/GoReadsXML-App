package appxml

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ForumQueueItem describes one selected forum branch resolved to its RuTracker forum_id.
type ForumQueueItem struct {
	Branch  string   `json:"branch"`
	Parts   []string `json:"parts"`
	ForumID string   `json:"forum_id"`
	URL     string   `json:"url"`
	Count   int      `json:"count"`
}

func forumQueuePath(rootDir string) string {
	return filepath.Join(rootDir, "local_data", "textdata", "auto_queue.json")
}

func extractForumIDFromRawBlock(rawBlock []byte) string {
	idx := bytes.Index(rawBlock, []byte("<forum"))
	if idx < 0 {
		return ""
	}
	sub := rawBlock[idx:]
	gt := bytes.IndexByte(sub, '>')
	if gt < 0 {
		return ""
	}
	return strings.TrimSpace(extractAttrFast(sub[:gt+1], []byte(`id="`)))
}

func canonicalBranchKey(parts []string) string {
	clean := make([]string, 0, len(parts))
	for _, p := range parts {
		tr := stripCDATA(p)
		tr = strings.ReplaceAll(tr, "&quot;", `"`)
		tr = strings.ReplaceAll(tr, "&#34;", `"`)
		tr = strings.ReplaceAll(tr, "&amp;", "&")
		tr = strings.TrimSpace(tr)
		if tr != "" {
			clean = append(clean, strings.ToLower(tr))
		}
	}
	return strings.Join(clean, " > ")
}

func probeForumIDFromSliceArchive(parentCtx context.Context, rootDir string, parts []string) string {
	if len(parts) == 0 {
		return ""
	}
	rel := sliceRelFromForum(strings.Join(parts, " - "))
	xzPath := filepath.Join(rootDir, "local_data", "xml", "archives", rel+".xml.xz")
	if _, err := os.Stat(xzPath); err != nil {
		return ""
	}
	ctx, cancel := context.WithCancel(context.WithoutCancel(parentCtx))
	defer cancel()
	found := ""
	_ = FastScanRawBlocksFromXZ(ctx, xzPath, func(_ RawTorrent, rawBlock []byte, _ float64) error {
		if fid := extractForumIDFromRawBlock(rawBlock); fid != "" {
			found = fid
			cancel()
			return context.Canceled
		}
		return nil
	})
	return found
}

func enrichCatsTreeWithForumIDs(parentCtx context.Context, rootDir string, p *catsTreePayload) bool {
	if p == nil || len(p.Branches) == 0 {
		return false
	}
	updated := false
	missing := make(map[string]int)
	for i, br := range p.Branches {
		if br.ForumID == "" && len(br.Parts) > 0 {
			if fid := probeForumIDFromSliceArchive(parentCtx, rootDir, br.Parts); fid != "" {
				p.Branches[i].ForumID = fid
				updated = true
				continue
			}
			missing[canonicalBranchKey(br.Parts)] = i
		}
	}
	if len(missing) > 0 {
		arc := InspectPrimaryArchive(rootDir)
		if arc.Ready {
			xzPath := filepath.Join(rootDir, filepath.FromSlash(arc.RelPath))
			ctx, cancel := context.WithTimeout(context.WithoutCancel(parentCtx), 3*time.Minute)
			defer cancel()

			_ = FastScanRawBlocksFromXZ(ctx, xzPath, func(rt RawTorrent, rawBlock []byte, _ float64) error {
				if len(missing) == 0 {
					cancel()
					return context.Canceled
				}
				parts := splitForumPathParts(rt.Forum)
				if len(parts) == 0 {
					return nil
				}
				key := canonicalBranchKey(parts)
				idx, want := missing[key]
				if !want {
					return nil
				}
				if fid := extractForumIDFromRawBlock(rawBlock); fid != "" {
					p.Branches[idx].ForumID = fid
					delete(missing, key)
					updated = true
					if len(missing) == 0 {
						cancel()
						return context.Canceled
					}
				}
				return nil
			})
		}
	}

	if updated {
		if rawTree, err := json.Marshal(p); err == nil {
			_ = os.WriteFile(catsTreePath(rootDir), rawTree, 0o600)
			invalidateCatsTreeCache()
		}
	}
	return updated
}

func buildForumQueueBranchURL(forumID, sortParam, orderParam string) string {
	u := "https://rutracker.org/forum/viewforum.php?f=" + forumID
	if s := strings.TrimSpace(sortParam); s != "" {
		u += "&sort=" + s
	}
	if o := strings.TrimSpace(orderParam); o != "" {
		u += "&order=" + o
	}
	return u
}

// SaveForumAutoQueue expands selected category paths into leaf branches using exact ForumIDs from cats_tree.json.
func SaveForumAutoQueue(ctx context.Context, rootDir string, targets [][]string, sortParam, orderParam string) []ForumQueueItem {
	qPath := forumQueuePath(rootDir)
	_ = os.MkdirAll(filepath.Dir(qPath), 0o750)
	sortCfgPath := filepath.Join(filepath.Dir(qPath), "grab_sort.json")
	if rawCfg, err := json.Marshal(map[string]string{"sort": strings.TrimSpace(sortParam), "order": strings.TrimSpace(orderParam)}); err == nil {
		_ = os.WriteFile(sortCfgPath, rawCfg, 0o600)
	}

	p, ok := loadCatsTreePayload(rootDir)
	if !ok || len(targets) == 0 {
		_ = os.WriteFile(qPath, []byte("[]\n"), 0o600)
		return nil
	}

	needEnrich := false
	for _, br := range p.Branches {
		if br.ForumID == "" && matchesTargetBranch(br.Parts, targets) {
			needEnrich = true
			break
		}
	}
	if needEnrich {
		_ = enrichCatsTreeWithForumIDs(ctx, rootDir, &p)
	}

	var items []ForumQueueItem
	for _, br := range p.Branches {
		if !matchesTargetBranch(br.Parts, targets) || br.ForumID == "" {
			continue
		}
		branchKey := strings.Join(br.Parts, " > ")
		items = append(items, ForumQueueItem{
			Branch:  branchKey,
			Parts:   append([]string(nil), br.Parts...),
			ForumID: br.ForumID,
			URL:     buildForumQueueBranchURL(br.ForumID, sortParam, orderParam),
			Count:   br.Count,
		})
	}

	if raw, err := json.MarshalIndent(items, "", "  "); err == nil {
		_ = os.WriteFile(qPath, raw, 0o600)
	}
	return items
}

// LoadForumAutoQueue reads the saved branch queue from local_data/textdata/auto_queue.json.
func LoadForumAutoQueue(rootDir string) []ForumQueueItem {
	raw, err := os.ReadFile(forumQueuePath(rootDir))
	if err != nil {
		return nil
	}
	var items []ForumQueueItem
	if json.Unmarshal(raw, &items) != nil {
		return nil
	}
	return items
}
