package appxml

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	searchBufPool       = sync.Pool{New: func() any { b := make([]byte, 64*1024); return &b }}
	globalArcReadyCache sync.Map
)

func betterTopMetric(a, b int64, desc bool) bool {
	if desc {
		return a > b
	}
	return a < b
}

func trimTopWorkerHits(hits []SearchHitRow, maxKeep int, sortMode string) ([]SearchHitRow, int64) {
	sortUnifiedSearchHits(hits, sortMode)
	if len(hits) > maxKeep {
		hits = hits[:maxKeep]
	}
	if len(hits) < maxKeep {
		return hits, 0
	}
	last := hits[len(hits)-1]
	if strings.HasPrefix(sortMode, "size_") {
		return hits, last.SizeBytes
	}
	return hits, int64(last.ID)
}

func scanSingleSliceFile(fp, arcDir string, terms, scopes []string, idQuery int, strictID bool, needHits int, arcCache *sync.Map, topKeep int, topSort string) ([]SearchHitRow, map[string]int) {
	f, err := os.Open(fp) // #nosec G304
	if err != nil {
		return nil, nil
	}
	defer func() { _ = f.Close() }()

	counts := make(map[string]int, 4)
	var hits []SearchHitRow
	isFallback := len(scopes) > 0 && strings.HasSuffix(fp, "full_index.tsv")
	useTopCutoff := topKeep > 0 && (topSort == "size_desc" || topSort == "size_asc" || topSort == "id_desc" || topSort == "id_asc")
	topBySize := strings.HasPrefix(topSort, "size_")
	topDesc := strings.HasSuffix(topSort, "_desc")
	var cutoffVal int64
	hasCutoff := false

	rawPtr := searchBufPool.Get().(*[]byte)
	defer searchBufPool.Put(rawPtr)

	sc := bufio.NewScanner(f)
	sc.Buffer(*rawPtr, 4*1024*1024)
	for sc.Scan() {
		line := sc.Text()
		tab1 := strings.IndexByte(line, '\t')
		if tab1 < 0 {
			continue
		}
		title := line[:tab1]
		rest1 := line[tab1+1:]
		tab2 := strings.IndexByte(rest1, '\t')
		if tab2 < 0 {
			continue
		}
		forum := rest1[:tab2]
		if isFallback && !matchScopesBranch(forum, scopes) {
			continue
		}
		rest2 := rest1[tab2+1:]
		tab3 := strings.IndexByte(rest2, '\t')
		if tab3 < 0 {
			continue
		}
		rest3 := rest2[tab3+1:]
		tab4 := strings.IndexByte(rest3, '\t')
		var hashStr, idStr string
		if tab4 >= 0 {
			hashStr = rest3[:tab4]
			idStr = rest3[tab4+1:]
		} else {
			hashStr = rest3
		}
		topicID := 0
		if idStr != "" {
			topicID, _ = strconv.Atoi(strings.TrimSpace(idStr))
		}
		matchedID := idQuery > 0 && topicID == idQuery
		if !matchedID && (strictID || !matchAllTerms(strings.ToLower(title), terms)) {
			continue
		}
		counts[forum]++
		if needHits <= 0 || (!useTopCutoff && len(hits) >= needHits) {
			continue
		}
		szBytes, _ := strconv.ParseInt(rest2[:tab3], 10, 64)
		if useTopCutoff && hasCutoff {
			metric := int64(topicID)
			if topBySize {
				metric = szBytes
			}
			if !betterTopMetric(metric, cutoffVal, topDesc) {
				continue
			}
		}
		v, ok := arcCache.Load(forum)
		if !ok {
			_, stErr := os.Stat(filepath.Join(arcDir, sliceRelFromForum(forum)+".xml.xz"))
			v = stErr == nil
			arcCache.Store(forum, v)
		}
		hits = append(hits, SearchHitRow{
			ID:        topicID,
			Source:    "xml",
			Title:     title,
			Forum:     forum,
			Size:      formatBytesShort(szBytes),
			SizeBytes: szBytes,
			Hash:      hashStr,
			InfoReady: v.(bool),
		})
		if useTopCutoff && len(hits) >= topKeep*2 {
			hits, cutoffVal = trimTopWorkerHits(hits, topKeep, topSort)
			hasCutoff = len(hits) >= topKeep
		}
	}
	if useTopCutoff && len(hits) > topKeep {
		hits, _ = trimTopWorkerHits(hits, topKeep, topSort)
	}
	return hits, counts
}

// SearchInXMLBase scans modular .tsv files and local_data/forum_cards, merges records, and sorts results.
func SearchInXMLBase(rootDir, query string, scopes []string, limit int, sortBy ...string) ([]SearchHitRow, map[string]int, int64, string) {
	start := time.Now()
	qLow := strings.ToLower(strings.TrimSpace(query))
	sortMode := ""
	if len(sortBy) > 0 {
		sortMode = strings.TrimSpace(sortBy[0])
	}
	branchCounts := make(map[string]int)
	if qLow == "" && (sortMode == "" || sortMode == "relevance") {
		return nil, branchCounts, 0, ""
	}
	idQuery, strictID := parsePositiveIDQuery(qLow)
	terms := strings.Fields(qLow)

	isOldMode := strings.HasPrefix(sortMode, "old")
	isStatOnlyMode := strings.HasPrefix(sortMode, "seeders_") || strings.HasPrefix(sortMode, "leechers_") || strings.HasPrefix(sortMode, "downloads_")
	if (isOldMode || isStatOnlyMode) && limit > 0 {
		forumCounts := make(map[string]int)
		forumHits := searchInForumCards(rootDir, terms, scopes, idQuery, strictID, forumCounts)
		merged := mergeXMLAndForumHits(nil, forumHits)
		filtered := merged[:0]
		for _, row := range merged {
			switch {
			case isOldMode:
				if row.InfoOld {
					filtered = append(filtered, row)
				}
			case strings.HasPrefix(sortMode, "seeders_"):
				if row.Seeders > 0 {
					filtered = append(filtered, row)
				}
			case strings.HasPrefix(sortMode, "leechers_"):
				if row.Leechers > 0 {
					filtered = append(filtered, row)
				}
			case strings.HasPrefix(sortMode, "downloads_"):
				if row.Downloads > 0 {
					filtered = append(filtered, row)
				}
			}
		}
		sortUnifiedSearchHits(filtered, sortMode)
		if len(filtered) > limit {
			filtered = filtered[:limit]
		}
		return filtered, forumCounts, time.Since(start).Milliseconds(), "forum_cards + xml"
	}

	files := collectTargetSliceFiles(rootDir, scopes)
	srcLabel := fmt.Sprintf("модули (%d ф., %d пот.)", len(files), max(runtime.NumCPU(), 2))
	if len(files) == 0 {
		fb := filepath.Join(rootDir, "local_data", "xml", "full_index.tsv")
		if _, err := os.Stat(fb); err == nil {
			files = []string{fb}
			srcLabel = "full_index.tsv"
		}
	}

	isTopSort := sortMode == "size_desc" || sortMode == "size_asc" || sortMode == "id_desc" || sortMode == "id_asc"
	scanLimit := limit
	if limit > 0 && sortMode != "" && sortMode != "relevance" && !isTopSort {
		scanLimit = max(limit*100, 50000)
	}

	var forumHits []ForumGameRecord
	forumCounts := make(map[string]int)
	var forumWg sync.WaitGroup
	forumWg.Add(1)
	go func() {
		defer forumWg.Done()
		forumHits = searchInForumCards(rootDir, terms, scopes, idQuery, strictID, forumCounts)
	}()

	if len(files) > 1 {
		type fileSized struct {
			path string
			size int64
		}
		sized := make([]fileSized, len(files))
		for i, fp := range files {
			var sz int64
			if st, err := os.Stat(fp); err == nil {
				sz = st.Size()
			}
			sized[i] = fileSized{path: fp, size: sz}
		}
		sort.Slice(sized, func(i, j int) bool { return sized[i].size > sized[j].size })
		for i := range sized {
			files[i] = sized[i].path
		}
	}

	arcDir := filepath.Join(rootDir, "local_data", "xml", "archives")
	jobs := make(chan string, len(files))
	for _, fp := range files {
		jobs <- fp
	}
	close(jobs)

	var mu sync.Mutex
	var xmlHits []SearchHitRow
	fileNeed := scanLimit
	if isTopSort {
		fileNeed = 1 << 30
	}
	var wg sync.WaitGroup
	workers := min(max(runtime.NumCPU(), 2), max(len(files), 1))
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for fp := range jobs {
				localHits, localCnt := scanSingleSliceFile(fp, arcDir, terms, scopes, idQuery, strictID, fileNeed, &globalArcReadyCache, limit, sortMode)
				if len(localCnt) == 0 && len(localHits) == 0 {
					continue
				}
				if isTopSort && len(localHits) > limit {
					sortUnifiedSearchHits(localHits, sortMode)
					localHits = localHits[:limit]
				}
				mu.Lock()
				for k, v := range localCnt {
					branchCounts[k] += v
				}
				if isTopSort {
					xmlHits = append(xmlHits, localHits...)
				} else if scanLimit > 0 && len(xmlHits) < scanLimit && len(localHits) > 0 {
					need := min(scanLimit-len(xmlHits), len(localHits))
					xmlHits = append(xmlHits, localHits[:need]...)
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	forumWg.Wait()

	for k, v := range forumCounts {
		if branchCounts[k] == 0 {
			branchCounts[k] = v
		}
	}

	if limit == 0 {
		return nil, branchCounts, time.Since(start).Milliseconds(), srcLabel
	}

	merged := mergeXMLAndForumHits(xmlHits, forumHits)
	switch {
	case strings.HasPrefix(sortMode, "old"):
		onlyOld := merged[:0]
		for _, row := range merged {
			if row.InfoOld {
				onlyOld = append(onlyOld, row)
			}
		}
		merged = onlyOld
		sortUnifiedSearchHits(merged, sortMode)
	case sortMode != "" && sortMode != "relevance":
		sortUnifiedSearchHits(merged, sortMode)
	case idQuery > 0:
		for i := range merged {
			if merged[i].ID == idQuery && i > 0 {
				hit := merged[i]
				copy(merged[1:i+1], merged[:i])
				merged[0] = hit
			}
		}
	}
	if len(merged) > limit {
		merged = merged[:limit]
	}

	if len(merged) > 0 {
		haveForumID := make(map[int]bool, len(forumHits))
		for _, fc := range forumHits {
			haveForumID[fc.ID] = true
		}
		needMovedIDs := make(map[int]bool)
		for _, row := range merged {
			if row.Source == "xml" && row.ID > 0 && !haveForumID[row.ID] {
				needMovedIDs[row.ID] = true
			}
		}
		if len(needMovedIDs) > 0 {
			extraForum := lookupForumCardsByIDs(rootDir, needMovedIDs)
			if len(extraForum) > 0 {
				xmlIDMap := buildXMLBranchForumIDMap(rootDir)
				extraByID := make(map[int]ForumGameRecord, len(extraForum))
				for _, fc := range extraForum {
					extraByID[fc.ID] = fc
				}
				for i := range merged {
					if merged[i].Source == "xml" && merged[i].ID > 0 {
						if fc, ok := extraByID[merged[i].ID]; ok {
							applyForumCardToXMLHit(&merged[i], fc, xmlIDMap)
						}
					}
				}
				if sortMode != "" && sortMode != "relevance" {
					sortUnifiedSearchHits(merged, sortMode)
				}
			}
		}
	}
	return merged, branchCounts, time.Since(start).Milliseconds(), srcLabel
}
