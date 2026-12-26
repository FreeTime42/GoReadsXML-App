package appxml

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// SearchHitRow represents one unified record from XML base, forum_cards, or both merged.
type SearchHitRow struct {
	ID          int            `json:"id,omitempty"`
	URL         string         `json:"url,omitempty"`
	Source      string         `json:"source"`
	Title       string         `json:"title"`
	Forum       string         `json:"forum"`
	ForumID     int            `json:"forum_id,omitempty"`
	Size        string         `json:"size"`
	SizeBytes   int64          `json:"size_bytes,omitempty"`
	Hash        string         `json:"hash,omitempty"`
	InfoReady   bool           `json:"info_ready"`
	InfoOld     bool           `json:"info_old,omitempty"`
	Seeders     int            `json:"seeders"`
	Leechers    int            `json:"leechers"`
	Downloads   int            `json:"downloads"`
	Author      string         `json:"author,omitempty"`
	Date        string         `json:"date,omitempty"`
	Status      string         `json:"status,omitempty"`
	AltVersions []SearchHitRow `json:"alt_versions,omitempty"`
}

func formatBytesShort(b int64) string {
	if b <= 0 {
		return "0 МБ"
	}
	gb := float64(b) / (1024.0 * 1024.0 * 1024.0)
	if gb >= 0.1 {
		return fmt.Sprintf("%.2f ГБ", gb)
	}
	return fmt.Sprintf("%.1f МБ", float64(b)/(1024.0*1024.0))
}

func splitForumSegments(raw string) []string {
	norm := strings.NewReplacer(" > ", "\n", ">", "\n", " - ", "\n", "\\", "\n", "/", "\n").Replace(raw)
	var out []string
	for _, p := range strings.Split(norm, "\n") {
		if tr := strings.TrimSpace(p); tr != "" {
			out = append(out, sanitizeSliceName(tr))
		}
	}
	return out
}

func sliceRelFromForum(forum string) string {
	return filepath.Join(splitForumSegments(forum)...)
}

func directSliceRelFromForum(forum string) string {
	norm := strings.NewReplacer(" > ", "\n", " - ", "\n").Replace(forum)
	var out []string
	for _, p := range strings.Split(norm, "\n") {
		if tr := sanitizeSliceName(strings.TrimSpace(p)); tr != "" {
			out = append(out, tr)
		}
	}
	return filepath.Join(out...)
}

func resolveForumArcFile(arcDir, forum string) (string, bool) {
	if rel := directSliceRelFromForum(forum); rel != "" {
		cand := filepath.Join(arcDir, rel+".xml.xz")
		if _, err := os.Stat(cand); err == nil {
			return cand, true
		}
	}
	if rel := sliceRelFromForum(forum); rel != "" {
		cand := filepath.Join(arcDir, rel+".xml.xz")
		if _, err := os.Stat(cand); err == nil {
			return cand, true
		}
	}
	return "", false
}

func matchAllTerms(titleLower string, terms []string) bool {
	for _, t := range terms {
		if !strings.Contains(titleLower, t) {
			return false
		}
	}
	return true
}

func isUpdatedTorrentDiff(_ string, xmlBytes int64, fc ForumGameRecord) bool {
	if xmlBytes > 0 && fc.SizeBytes > 0 {
		diff := xmlBytes - fc.SizeBytes
		if diff < 0 {
			diff = -diff
		}
		return diff > xmlBytes/100+1024*1024
	}
	return false
}

func buildXMLBranchForumIDMap(rootDir string) map[string]int {
	p, ok := loadCatsTreePayload(rootDir)
	if !ok || len(p.Branches) == 0 {
		return nil
	}
	m := make(map[string]int, len(p.Branches))
	for _, br := range p.Branches {
		fid, err := strconv.Atoi(strings.TrimSpace(br.ForumID))
		if err != nil || fid <= 0 || len(br.Parts) == 0 {
			continue
		}
		if key := strings.ToLower(strings.Join(splitForumSegments(strings.Join(br.Parts, " > ")), " > ")); key != "" {
			m[key] = fid
		}
	}
	return m
}

func resolveXMLForumID(xmlForum string, idMap map[string]int) int {
	if len(idMap) == 0 || xmlForum == "" {
		return 0
	}
	segs := splitForumSegments(xmlForum)
	if len(segs) < 2 {
		return 0
	}
	return idMap[strings.ToLower(strings.Join(segs, " > "))]
}

func isForumIDMovedDiff(xmlForumID, forumBranchID int) bool {
	return xmlForumID > 0 && forumBranchID > 0 && xmlForumID != forumBranchID
}

func applyForumCardToXMLHit(xh *SearchHitRow, fc ForumGameRecord, xmlIDMap map[string]int) {
	if xh.ForumID <= 0 {
		xh.ForumID = resolveXMLForumID(xh.Forum, xmlIDMap)
	}
	hasDiff := isUpdatedTorrentDiff(xh.Title, xh.SizeBytes, fc) || isForumIDMovedDiff(xh.ForumID, fc.ForumID)
	var xmlSnap SearchHitRow
	if hasDiff {
		xmlSnap = *xh
		xmlSnap.Source = "xml"
		xmlSnap.AltVersions = nil
	}
	xh.Source = "both"
	xh.ID, xh.URL = fc.ID, fc.URL
	xh.Seeders, xh.Leechers, xh.Downloads = fc.Seeders, fc.Leechers, fc.Downloads
	xh.Author, xh.Date, xh.Status = fc.Author, fc.LastPostAt, fc.Status
	if fc.ForumID > 0 {
		xh.ForumID = fc.ForumID
	}
	if hasDiff {
		xh.InfoOld = true
		xh.AltVersions = []SearchHitRow{xmlSnap}
		if fc.Title != "" {
			xh.Title = fc.Title
		}
		if fc.Branch != "" {
			xh.Forum = fc.Branch
		}
		if fc.SizeBytes > 0 {
			xh.SizeBytes, xh.Size = fc.SizeBytes, formatBytesShort(fc.SizeBytes)
		} else if fc.Size != "" {
			xh.Size = fc.Size
		}
	} else if xh.SizeBytes <= 0 && fc.SizeBytes > 0 {
		xh.SizeBytes, xh.Size = fc.SizeBytes, formatBytesShort(fc.SizeBytes)
	}
	if xh.Forum == "" {
		xh.Forum = fc.Branch
	}
}

func matchScopesBranch(branch string, scopes []string) bool {
	if len(scopes) == 0 {
		return true
	}
	fNorm := strings.Join(splitForumSegments(branch), " > ")
	for _, scItem := range scopes {
		sNorm := strings.Join(splitForumSegments(scItem), " > ")
		if fNorm == sNorm || strings.HasPrefix(fNorm, sNorm+" > ") {
			return true
		}
	}
	return false
}

func collectTargetSliceFiles(rootDir string, scopes []string) []string {
	slicesDir := filepath.Join(rootDir, "local_data", "xml", "slices")
	if len(scopes) == 0 {
		var all []string
		_ = filepath.WalkDir(slicesDir, func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.HasSuffix(strings.ToLower(d.Name()), ".tsv") {
				all = append(all, p)
			}
			return nil
		})
		return all
	}
	seen := make(map[string]bool, 64)
	var files []string
	for _, sc := range scopes {
		segs := splitForumSegments(sc)
		if len(segs) == 0 {
			continue
		}
		dirTarget := filepath.Join(append([]string{slicesDir}, segs...)...)
		fileTarget := dirTarget + ".tsv"
		if st, err := os.Stat(fileTarget); err == nil && !st.IsDir() && !seen[fileTarget] {
			seen[fileTarget] = true
			files = append(files, fileTarget)
		}
		if st, err := os.Stat(dirTarget); err == nil && st.IsDir() {
			_ = filepath.WalkDir(dirTarget, func(p string, d fs.DirEntry, err error) error {
				if err == nil && !d.IsDir() && strings.HasSuffix(strings.ToLower(d.Name()), ".tsv") && !seen[p] {
					seen[p] = true
					files = append(files, p)
				}
				return nil
			})
		}
	}
	return files
}

func sortUnifiedSearchHits(rows []SearchHitRow, sortBy string) {
	asc := strings.HasSuffix(sortBy, "_asc")
	field := strings.TrimSuffix(strings.TrimSuffix(sortBy, "_asc"), "_desc")
	switch field {
	case "seeders":
		sort.SliceStable(rows, func(i, j int) bool {
			if rows[i].Seeders != rows[j].Seeders {
				if asc {
					return rows[i].Seeders < rows[j].Seeders
				}
				return rows[i].Seeders > rows[j].Seeders
			}
			return rows[i].Downloads > rows[j].Downloads
		})
	case "leechers":
		sort.SliceStable(rows, func(i, j int) bool {
			if rows[i].Leechers != rows[j].Leechers {
				if asc {
					return rows[i].Leechers < rows[j].Leechers
				}
				return rows[i].Leechers > rows[j].Leechers
			}
			return rows[i].Seeders > rows[j].Seeders
		})
	case "downloads":
		sort.SliceStable(rows, func(i, j int) bool {
			if rows[i].Downloads != rows[j].Downloads {
				if asc {
					return rows[i].Downloads < rows[j].Downloads
				}
				return rows[i].Downloads > rows[j].Downloads
			}
			return rows[i].Seeders > rows[j].Seeders
		})
	case "size":
		sort.SliceStable(rows, func(i, j int) bool {
			if asc {
				return rows[i].SizeBytes < rows[j].SizeBytes
			}
			return rows[i].SizeBytes > rows[j].SizeBytes
		})
	case "date":
		sort.SliceStable(rows, func(i, j int) bool {
			if asc {
				return rows[i].Date < rows[j].Date
			}
			return rows[i].Date > rows[j].Date
		})
	case "title":
		sort.SliceStable(rows, func(i, j int) bool {
			a, b := strings.ToLower(rows[i].Title), strings.ToLower(rows[j].Title)
			if asc {
				return a < b
			}
			return a > b
		})
	case "id", "old":
		sort.SliceStable(rows, func(i, j int) bool {
			if asc {
				return rows[i].ID < rows[j].ID
			}
			return rows[i].ID > rows[j].ID
		})
	}
}

func parsePositiveIDQuery(q string) (int, bool) {
	s := strings.TrimSpace(q)
	hasHash := strings.HasPrefix(s, "#")
	s = strings.TrimPrefix(s, "#")
	if len(s) < 2 || len(s) > 9 {
		return 0, false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
	}
	v, _ := strconv.Atoi(s)
	return v, hasHash && v > 0
}
