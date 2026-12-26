package appxml

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// SearchHitRow represents one unified record from XML base, forum_cards, or both merged.
type SearchHitRow struct {
	ID          int            `json:"id,omitempty"`
	URL         string         `json:"url,omitempty"`
	Source      string         `json:"source"` // "both", "xml", "forum"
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
		key := strings.ToLower(strings.Join(splitForumSegments(strings.Join(br.Parts, " > ")), " > "))
		if key != "" {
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
	key := strings.ToLower(strings.Join(segs, " > "))
	return idMap[key]
}

func isForumIDMovedDiff(xmlForumID, forumBranchID int) bool {
	return xmlForumID > 0 && forumBranchID > 0 && xmlForumID != forumBranchID
}

func applyForumCardToXMLHit(xh *SearchHitRow, fc ForumGameRecord, xmlIDMap map[string]int) {
	if xh.ForumID <= 0 {
		xh.ForumID = resolveXMLForumID(xh.Forum, xmlIDMap)
	}
	isOld := isUpdatedTorrentDiff(xh.Title, xh.SizeBytes, fc)
	branchMoved := isForumIDMovedDiff(xh.ForumID, fc.ForumID)
	hasDiff := isOld || branchMoved
	var xmlSnap SearchHitRow
	if hasDiff {
		xmlSnap = *xh
		xmlSnap.Source = "xml"
		xmlSnap.AltVersions = nil
	}
	xh.Source = "both"
	xh.ID = fc.ID
	xh.URL = fc.URL
	xh.Seeders = fc.Seeders
	xh.Leechers = fc.Leechers
	xh.Downloads = fc.Downloads
	xh.Author = fc.Author
	xh.Date = fc.LastPostAt
	xh.Status = fc.Status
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
			xh.SizeBytes = fc.SizeBytes
			xh.Size = formatBytesShort(fc.SizeBytes)
		} else if fc.Size != "" {
			xh.Size = fc.Size
		}
	} else if xh.SizeBytes <= 0 && fc.SizeBytes > 0 {
		xh.SizeBytes = fc.SizeBytes
		xh.Size = formatBytesShort(fc.SizeBytes)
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

type cachedMovedXMLInfo struct {
	title     string
	forum     string
	forumID   int
	sizeBytes int64
	hash      string
	infoReady bool
}

var (
	xmlMissingIDsCache sync.Map
	xmlMovedHitsCache  sync.Map
)

var forumCardsMemCache = struct {
	mu   sync.RWMutex
	sig  string
	all  []ForumGameRecord
	byID map[int]ForumGameRecord
	lows []string
}{byID: make(map[int]ForumGameRecord)}

func getCachedForumCards(rootDir string) ([]ForumGameRecord, map[int]ForumGameRecord, []string) {
	baseDir := forumCardsDir(rootDir)
	entries, err := os.ReadDir(baseDir)
	if err != nil {
		return nil, nil, nil
	}
	var sigB strings.Builder
	var fileNames []string
	for _, d := range entries {
		if d.IsDir() || !strings.HasSuffix(strings.ToLower(d.Name()), "_b.jsonl") {
			continue
		}
		info, iErr := d.Info()
		if iErr != nil {
			continue
		}
		fileNames = append(fileNames, d.Name())
		fmt.Fprintf(&sigB, "%s:%d:%d;", d.Name(), info.Size(), info.ModTime().UnixNano())
	}
	sig := sigB.String()
	forumCardsMemCache.mu.RLock()
	if forumCardsMemCache.sig == sig && sig != "" {
		all, byID, lows := forumCardsMemCache.all, forumCardsMemCache.byID, forumCardsMemCache.lows
		forumCardsMemCache.mu.RUnlock()
		return all, byID, lows
	}
	forumCardsMemCache.mu.RUnlock()

	type parsedChunk struct {
		recs []ForumGameRecord
		lows []string
	}
	chunks := make([]parsedChunk, len(fileNames))
	jobs := make(chan int, len(fileNames))
	for i := range fileNames {
		jobs <- i
	}
	close(jobs)
	var wg sync.WaitGroup
	workers := min(max(runtime.NumCPU(), 2), max(len(fileNames), 1))
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rawPtr := searchBufPool.Get().(*[]byte)
			defer searchBufPool.Put(rawPtr)
			for idx := range jobs {
				f, oErr := os.Open(filepath.Join(baseDir, fileNames[idx])) // #nosec G304
				if oErr != nil {
					continue
				}
				var ch parsedChunk
				sc := bufio.NewScanner(f)
				sc.Buffer(*rawPtr, 4*1024*1024)
				for sc.Scan() {
					raw := bytes.TrimSpace(sc.Bytes())
					if len(raw) == 0 {
						continue
					}
					var rec ForumGameRecord
					if json.Unmarshal(raw, &rec) != nil || rec.ID <= 0 {
						continue
					}
					ch.recs = append(ch.recs, rec)
					ch.lows = append(ch.lows, strings.ToLower(rec.Title))
				}
				_ = f.Close()
				chunks[idx] = ch
			}
		}()
	}
	wg.Wait()

	total := 0
	for _, ch := range chunks {
		total += len(ch.recs)
	}
	all := make([]ForumGameRecord, 0, total)
	lows := make([]string, 0, total)
	byID := make(map[int]ForumGameRecord, total)
	for _, ch := range chunks {
		for i, rec := range ch.recs {
			all = append(all, rec)
			lows = append(lows, ch.lows[i])
			byID[rec.ID] = rec
		}
	}
	forumCardsMemCache.mu.Lock()
	forumCardsMemCache.sig = sig
	forumCardsMemCache.all = all
	forumCardsMemCache.byID = byID
	forumCardsMemCache.lows = lows
	forumCardsMemCache.mu.Unlock()
	return all, byID, lows
}

func searchInForumCards(rootDir string, terms, scopes []string, idQuery int, strictID bool, branchCounts map[string]int) []ForumGameRecord {
	all, _, lows := getCachedForumCards(rootDir)
	if len(all) == 0 {
		return nil
	}
	var matched []ForumGameRecord
	for i, rec := range all {
		matchedID := idQuery > 0 && rec.ID == idQuery
		if !matchedID && (strictID || !matchAllTerms(lows[i], terms)) {
			continue
		}
		if !matchScopesBranch(rec.Branch, scopes) {
			continue
		}
		if branchCounts != nil && rec.Branch != "" {
			branchCounts[rec.Branch]++
		}
		matched = append(matched, rec)
	}
	return matched
}

func mergeXMLAndForumHits(xmlHits []SearchHitRow, forumHits []ForumGameRecord) []SearchHitRow {
	if len(forumHits) == 0 {
		for i := range xmlHits {
			if xmlHits[i].Source == "" {
				xmlHits[i].Source = "xml"
			}
		}
		return xmlHits
	}
	rootDir := resolveProjectRoot()
	xmlIDMap := buildXMLBranchForumIDMap(rootDir)

	byID := make(map[int]int, len(forumHits))
	usedForum := make([]bool, len(forumHits))
	for i, fc := range forumHits {
		byID[fc.ID] = i
	}

	out := make([]SearchHitRow, 0, len(xmlHits)+len(forumHits))
	for _, xh := range xmlHits {
		xh.Source = "xml"
		fIdx := -1
		if xh.ID > 0 {
			if idx, ok := byID[xh.ID]; ok {
				fIdx = idx
			}
		}
		if fIdx >= 0 {
			usedForum[fIdx] = true
			applyForumCardToXMLHit(&xh, forumHits[fIdx], xmlIDMap)
		}
		out = append(out, xh)
	}

	var unmatched []ForumGameRecord
	for i, fc := range forumHits {
		if !usedForum[i] {
			unmatched = append(unmatched, fc)
		}
	}
	if len(unmatched) > 0 {
		out = append(out, resolveUnmatchedForumCards(unmatched, xmlIDMap)...)
	}
	applyForumDiffDBToRows(rootDir, out)
	return out
}

func resolveUnmatchedForumCards(cards []ForumGameRecord, xmlIDMap map[string]int) []SearchHitRow {
	rootDir := resolveProjectRoot()
	slicesDir := filepath.Join(rootDir, "local_data", "xml", "slices")
	arcDir := filepath.Join(rootDir, "local_data", "xml", "archives")

	byBranch := make(map[string][]int)
	for i, fc := range cards {
		byBranch[fc.Branch] = append(byBranch[fc.Branch], i)
	}

	out := make([]SearchHitRow, len(cards))
	for i, fc := range cards {
		sz := fc.Size
		if fc.SizeBytes > 0 {
			sz = formatBytesShort(fc.SizeBytes)
		}
		out[i] = SearchHitRow{
			ID:        fc.ID,
			URL:       fc.URL,
			Source:    "forum",
			Title:     fc.Title,
			Forum:     fc.Branch,
			ForumID:   fc.ForumID,
			Size:      sz,
			SizeBytes: fc.SizeBytes,
			InfoReady: false,
			Seeders:   fc.Seeders,
			Leechers:  fc.Leechers,
			Downloads: fc.Downloads,
			Author:    fc.Author,
			Date:      fc.LastPostAt,
			Status:    fc.Status,
		}
	}

	for branch, idxs := range byBranch {
		if branch == "" {
			continue
		}
		segs := splitForumSegments(branch)
		if len(segs) == 0 {
			continue
		}
		tsvPath := filepath.Join(append([]string{slicesDir}, segs...)...) + ".tsv"
		f, err := os.Open(tsvPath) // #nosec G304
		if err != nil {
			continue
		}
		needByID := make(map[int]int, len(idxs))
		for _, idx := range idxs {
			fc := cards[idx]
			if fc.ID > 0 {
				needByID[fc.ID] = idx
			}
		}
		_, stErr := os.Stat(filepath.Join(append([]string{arcDir}, segs...)...) + ".xml.xz")
		infoReady := stErr == nil

		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
		for sc.Scan() {
			cols := strings.Split(sc.Text(), "\t")
			if len(cols) < 5 {
				continue
			}
			hitIdx := -1
			if tid, aErr := strconv.Atoi(strings.TrimSpace(cols[4])); aErr == nil && tid > 0 {
				if idx, ok := needByID[tid]; ok {
					hitIdx = idx
				}
			}
			if hitIdx >= 0 {
				szBytes, _ := strconv.ParseInt(cols[2], 10, 64)
				fc := cards[hitIdx]
				xmlFID := resolveXMLForumID(cols[1], xmlIDMap)
				hasDiff := isUpdatedTorrentDiff(cols[0], szBytes, fc) || isForumIDMovedDiff(xmlFID, fc.ForumID)
				out[hitIdx].Source = "both"
				out[hitIdx].Hash = cols[3]
				out[hitIdx].InfoReady = infoReady
				if hasDiff {
					out[hitIdx].InfoOld = true
					xmlID := fc.ID
					if tid, aErr := strconv.Atoi(strings.TrimSpace(cols[4])); aErr == nil && tid > 0 {
						xmlID = tid
					}
					out[hitIdx].AltVersions = []SearchHitRow{{
						ID:        xmlID,
						Source:    "xml",
						Title:     cols[0],
						Forum:     cols[1],
						ForumID:   xmlFID,
						Size:      formatBytesShort(szBytes),
						SizeBytes: szBytes,
						Hash:      cols[3],
						InfoReady: infoReady,
					}}
				} else if szBytes > 0 {
					out[hitIdx].SizeBytes = szBytes
					out[hitIdx].Size = formatBytesShort(szBytes)
				}
			}
		}
		_ = f.Close()
	}

	var stillNeed []int
	stillByID := make(map[int]int)
	for i, row := range out {
		if row.Source == "forum" && row.ID > 0 {
			if _, knownMissing := xmlMissingIDsCache.Load(row.ID); knownMissing {
				continue
			}
			if mvRaw, ok := xmlMovedHitsCache.Load(row.ID); ok {
				mv := mvRaw.(cachedMovedXMLInfo)
				fc := cards[i]
				hasDiff := isUpdatedTorrentDiff(mv.title, mv.sizeBytes, fc) || isForumIDMovedDiff(mv.forumID, fc.ForumID)
				out[i].Source = "both"
				out[i].Hash = mv.hash
				out[i].InfoReady = mv.infoReady
				if hasDiff {
					out[i].InfoOld = true
					out[i].AltVersions = []SearchHitRow{{
						ID:        row.ID,
						Source:    "xml",
						Title:     mv.title,
						Forum:     mv.forum,
						ForumID:   mv.forumID,
						Size:      formatBytesShort(mv.sizeBytes),
						SizeBytes: mv.sizeBytes,
						Hash:      mv.hash,
						InfoReady: mv.infoReady,
					}}
				} else if mv.sizeBytes > 0 {
					out[i].SizeBytes = mv.sizeBytes
					out[i].Size = formatBytesShort(mv.sizeBytes)
				}
				continue
			}
			stillNeed = append(stillNeed, row.ID)
			stillByID[row.ID] = i
		}
	}
	if len(stillNeed) > 0 {
		initialNeed := append([]int(nil), stillNeed...)
		allSlices := collectTargetSliceFiles(rootDir, nil)
		jobs := make(chan string, len(allSlices))
		for _, fp := range allSlices {
			jobs <- fp
		}
		close(jobs)
		var mu sync.Mutex
		var wg sync.WaitGroup
		workers := min(max(runtime.NumCPU(), 2), max(len(allSlices), 1))
		for range workers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				rawPtr := searchBufPool.Get().(*[]byte)
				defer searchBufPool.Put(rawPtr)
				for fp := range jobs {
					mu.Lock()
					rem := len(stillByID)
					mu.Unlock()
					if rem == 0 {
						return
					}
					f, err := os.Open(fp) // #nosec G304
					if err != nil {
						continue
					}
					sc := bufio.NewScanner(f)
					sc.Buffer(*rawPtr, 4*1024*1024)
					for sc.Scan() {
						line := sc.Text()
						lastTab := strings.LastIndexByte(line, '\t')
						if lastTab < 0 {
							continue
						}
						tid, aErr := strconv.Atoi(strings.TrimSpace(line[lastTab+1:]))
						if aErr != nil || tid <= 0 {
							continue
						}
						mu.Lock()
						hitIdx, ok := stillByID[tid]
						if ok {
							delete(stillByID, tid)
						}
						mu.Unlock()
						if !ok {
							continue
						}
						cols := strings.Split(line, "\t")
						if len(cols) < 5 {
							continue
						}
						szBytes, _ := strconv.ParseInt(cols[2], 10, 64)
						fc := cards[hitIdx]
						xmlFID := resolveXMLForumID(cols[1], xmlIDMap)
						hasDiff := isUpdatedTorrentDiff(cols[0], szBytes, fc) || isForumIDMovedDiff(xmlFID, fc.ForumID)
						_, stErr := os.Stat(filepath.Join(arcDir, sliceRelFromForum(cols[1])+".xml.xz"))
						infoReady := stErr == nil
						xmlMovedHitsCache.Store(tid, cachedMovedXMLInfo{
							title:     cols[0],
							forum:     cols[1],
							forumID:   xmlFID,
							sizeBytes: szBytes,
							hash:      cols[3],
							infoReady: infoReady,
						})
						mu.Lock()
						out[hitIdx].Source = "both"
						out[hitIdx].Hash = cols[3]
						out[hitIdx].InfoReady = infoReady
						if hasDiff {
							out[hitIdx].InfoOld = true
							out[hitIdx].AltVersions = []SearchHitRow{{
								ID:        tid,
								Source:    "xml",
								Title:     cols[0],
								Forum:     cols[1],
								ForumID:   xmlFID,
								Size:      formatBytesShort(szBytes),
								SizeBytes: szBytes,
								Hash:      cols[3],
								InfoReady: infoReady,
							}}
						} else if szBytes > 0 {
							out[hitIdx].SizeBytes = szBytes
							out[hitIdx].Size = formatBytesShort(szBytes)
						}
						mu.Unlock()
					}
					_ = f.Close()
				}
			}()
		}
		wg.Wait()
		for _, id := range initialNeed {
			if _, stillMissing := stillByID[id]; stillMissing {
				xmlMissingIDsCache.Store(id, true)
			}
		}
	}
	return out
}

func lookupForumCardsByIDs(rootDir string, wantIDs map[int]bool) []ForumGameRecord {
	if len(wantIDs) == 0 {
		return nil
	}
	_, byID, _ := getCachedForumCards(rootDir)
	if len(byID) == 0 {
		return nil
	}
	out := make([]ForumGameRecord, 0, len(wantIDs))
	for id := range wantIDs {
		if rec, ok := byID[id]; ok {
			out = append(out, rec)
		}
	}
	return out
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
