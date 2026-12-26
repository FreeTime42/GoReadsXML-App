package appxml

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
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
		if info, iErr := d.Info(); iErr == nil {
			fileNames = append(fileNames, d.Name())
			fmt.Fprintf(&sigB, "%s:%d:%d;", d.Name(), info.Size(), info.ModTime().UnixNano())
		}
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
					if json.Unmarshal(raw, &rec) == nil && rec.ID > 0 {
						ch.recs = append(ch.recs, rec)
						ch.lows = append(ch.lows, strings.ToLower(rec.Title))
					}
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
	forumCardsMemCache.sig, forumCardsMemCache.all, forumCardsMemCache.byID, forumCardsMemCache.lows = sig, all, byID, lows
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
		if xh.ID > 0 {
			if idx, ok := byID[xh.ID]; ok {
				usedForum[idx] = true
				applyForumCardToXMLHit(&xh, forumHits[idx], xmlIDMap)
			}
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
