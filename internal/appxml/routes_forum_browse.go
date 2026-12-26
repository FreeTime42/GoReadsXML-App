package appxml

import (
	"bufio"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func readDirectForumPage(rootDir string, segs []string, q, sortBy, srcFilter string, page, limit int) ([]SearchHitRow, int, bool) {
	if len(segs) == 0 {
		return nil, 0, false
	}
	safe := make([]string, len(segs))
	for i, s := range segs {
		safe[i] = sanitizeSliceName(s)
	}
	tsvPath := filepath.Join(append([]string{rootDir, "local_data", "xml", "slices"}, safe...)...) + ".tsv"
	arcPath := filepath.Join(append([]string{rootDir, "local_data", "xml", "archives"}, safe...)...) + ".xml.xz"
	stArc, errArc := os.Stat(arcPath)
	infoReady := errArc == nil && !stArc.IsDir()

	idQuery, strictID := parsePositiveIDQuery(q)
	terms := strings.Fields(strings.ToLower(strings.TrimSpace(q)))

	var xmlRows []SearchHitRow
	hasSlice := false
	if f, err := os.Open(tsvPath); err == nil { // #nosec G304
		hasSlice = true
		var lines []string
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
		for sc.Scan() {
			line := sc.Text()
			if line != "" {
				lines = append(lines, line)
			}
		}
		_ = f.Close()

		xmlRows = make([]SearchHitRow, 0, len(lines))
		for i := len(lines) - 1; i >= 0; i-- {
			cols := strings.Split(lines[i], "\t")
			if len(cols) < 4 {
				continue
			}
			tid := 0
			if len(cols) >= 5 {
				tid, _ = strconv.Atoi(strings.TrimSpace(cols[4]))
			}
			matchedID := idQuery > 0 && tid == idQuery
			if !matchedID && (strictID || (len(terms) > 0 && !matchAllTerms(strings.ToLower(cols[0]), terms))) {
				continue
			}
			szB, _ := strconv.ParseInt(cols[2], 10, 64)
			xmlRows = append(xmlRows, SearchHitRow{
				ID:        tid,
				Title:     cols[0],
				Forum:     cols[1],
				Size:      formatBytesShort(szB),
				SizeBytes: szB,
				Hash:      cols[3],
				InfoReady: infoReady,
			})
		}
	}

	exactBranch := strings.Join(segs, " > ")
	branchScope := []string{exactBranch}
	rawForumHits := searchInForumCards(rootDir, terms, branchScope, idQuery, strictID, nil)
	var forumHits []ForumGameRecord
	if q != "" {
		forumHits = rawForumHits
	} else {
		for _, fh := range rawForumHits {
			normBranch := strings.Join(splitForumSegments(fh.Branch), " > ")
			if strings.EqualFold(normBranch, exactBranch) {
				forumHits = append(forumHits, fh)
			}
		}
	}
	if !hasSlice && len(forumHits) == 0 {
		return nil, 0, false
	}

	merged := enrichAndFilterForumRows(rootDir, xmlRows, forumHits, sortBy, srcFilter)

	total := len(merged)
	startIdx := (page - 1) * limit
	if startIdx >= total {
		return nil, total, true
	}
	endIdx := min(startIdx+limit, total)
	return merged[startIdx:endIdx], total, true
}

func (s *Server) registerForumBrowseRoutes(mux *http.ServeMux) {
	rootDir := resolveProjectRoot()
	mux.HandleFunc("GET /api/forum/browse", func(w http.ResponseWriter, r *http.Request) {
		rawPath := strings.TrimSpace(r.URL.Query().Get("path"))
		q := strings.TrimSpace(r.URL.Query().Get("q"))
		sortBy := strings.TrimSpace(r.URL.Query().Get("sort"))
		srcFilter := strings.TrimSpace(r.URL.Query().Get("src"))
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		if page < 1 {
			page = 1
		}
		if limit <= 0 || limit > 200 {
			limit = 100
		}

		var segs []string
		for _, p := range strings.Split(rawPath, ">") {
			if tr := strings.TrimSpace(p); tr != "" {
				segs = append(segs, tr)
			}
		}

		allNodes := GetCategorySummary(rootDir, segs)
		nodes := make([]CategoryStat, 0, len(allNodes))
		for _, n := range allNodes {
			if len(n.Path) > 0 && n.Path[len(n.Path)-1] == "__root__" {
				continue
			}
			nodes = append(nodes, n)
		}

		rows, total, hasDirect := readDirectForumPage(rootDir, segs, q, sortBy, srcFilter, page, limit)
		pages := 0
		if total > 0 {
			pages = (total + limit - 1) / limit
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"path": segs, "nodes": nodes, "has_direct": hasDirect,
			"total": total, "page": page, "pages": pages, "limit": limit, "rows": rows,
		})
	})
}
