package appxml

import (
	"bufio"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
)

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
			ID: fc.ID, URL: fc.URL, Source: "forum", Title: fc.Title, Forum: fc.Branch,
			ForumID: fc.ForumID, Size: sz, SizeBytes: fc.SizeBytes, Seeders: fc.Seeders,
			Leechers: fc.Leechers, Downloads: fc.Downloads, Author: fc.Author, Date: fc.LastPostAt, Status: fc.Status,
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
		f, err := os.Open(filepath.Join(append([]string{slicesDir}, segs...)...) + ".tsv") // #nosec G304
		if err != nil {
			continue
		}
		needByID := make(map[int]int, len(idxs))
		for _, idx := range idxs {
			if cards[idx].ID > 0 {
				needByID[cards[idx].ID] = idx
			}
		}
		_, infoReady := resolveForumArcFile(arcDir, branch)
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
		for sc.Scan() {
			cols := strings.Split(sc.Text(), "\t")
			if len(cols) < 5 {
				continue
			}
			tid, aErr := strconv.Atoi(strings.TrimSpace(cols[4]))
			if aErr != nil || tid <= 0 {
				continue
			}
			hitIdx, ok := needByID[tid]
			if !ok {
				continue
			}
			szBytes, _ := strconv.ParseInt(cols[2], 10, 64)
			fc := cards[hitIdx]
			xmlFID := resolveXMLForumID(cols[1], xmlIDMap)
			hasDiff := isUpdatedTorrentDiff(cols[0], szBytes, fc) || isForumIDMovedDiff(xmlFID, fc.ForumID)
			out[hitIdx].Source, out[hitIdx].Hash, out[hitIdx].InfoReady = "both", cols[3], infoReady
			if hasDiff {
				out[hitIdx].InfoOld = true
				out[hitIdx].AltVersions = []SearchHitRow{{
					ID: tid, Source: "xml", Title: cols[0], Forum: cols[1], ForumID: xmlFID,
					Size: formatBytesShort(szBytes), SizeBytes: szBytes, Hash: cols[3], InfoReady: infoReady,
				}}
			} else if szBytes > 0 {
				out[hitIdx].SizeBytes, out[hitIdx].Size = szBytes, formatBytesShort(szBytes)
			}
		}
		_ = f.Close()
	}

	var stillNeed []int
	stillByID := make(map[int]int)
	for i, row := range out {
		if row.Source != "forum" || row.ID <= 0 {
			continue
		}
		if _, knownMissing := xmlMissingIDsCache.Load(row.ID); knownMissing {
			continue
		}
		if mvRaw, ok := xmlMovedHitsCache.Load(row.ID); ok {
			mv := mvRaw.(cachedMovedXMLInfo)
			fc := cards[i]
			hasDiff := isUpdatedTorrentDiff(mv.title, mv.sizeBytes, fc) || isForumIDMovedDiff(mv.forumID, fc.ForumID)
			out[i].Source, out[i].Hash, out[i].InfoReady = "both", mv.hash, mv.infoReady
			if hasDiff {
				out[i].InfoOld = true
				out[i].AltVersions = []SearchHitRow{{
					ID: row.ID, Source: "xml", Title: mv.title, Forum: mv.forum, ForumID: mv.forumID,
					Size: formatBytesShort(mv.sizeBytes), SizeBytes: mv.sizeBytes, Hash: mv.hash, InfoReady: mv.infoReady,
				}}
			} else if mv.sizeBytes > 0 {
				out[i].SizeBytes, out[i].Size = mv.sizeBytes, formatBytesShort(mv.sizeBytes)
			}
			continue
		}
		stillNeed = append(stillNeed, row.ID)
		stillByID[row.ID] = i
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
						_, infoReady := resolveForumArcFile(arcDir, cols[1])
						xmlMovedHitsCache.Store(tid, cachedMovedXMLInfo{
							title: cols[0], forum: cols[1], forumID: xmlFID, sizeBytes: szBytes, hash: cols[3], infoReady: infoReady,
						})
						mu.Lock()
						out[hitIdx].Source, out[hitIdx].Hash, out[hitIdx].InfoReady = "both", cols[3], infoReady
						if hasDiff {
							out[hitIdx].InfoOld = true
							out[hitIdx].AltVersions = []SearchHitRow{{
								ID: tid, Source: "xml", Title: cols[0], Forum: cols[1], ForumID: xmlFID,
								Size: formatBytesShort(szBytes), SizeBytes: szBytes, Hash: cols[3], InfoReady: infoReady,
							}}
						} else if szBytes > 0 {
							out[hitIdx].SizeBytes, out[hitIdx].Size = szBytes, formatBytesShort(szBytes)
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
