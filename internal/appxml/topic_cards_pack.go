package appxml

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func syncBucketFilesIntoIndex(rootDir string, idx map[string]ForumDiffIndexEntry) bool {
	dbDir := forumDiffDBDir(rootDir)
	changed := false
	_ = filepath.WalkDir(dbDir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".json") || d.Name() == "index.json" {
			return nil
		}
		id := strings.TrimSuffix(d.Name(), ".json")
		if ent, ok := idx[id]; ok && ent.Status != "" {
			return nil
		}
		fc, ok := readTopicBucketCard(rootDir, id)
		if !ok || fc.ID == "" {
			return nil
		}
		st := "ok"
		if strings.TrimSpace(fc.Hash) == "" {
			st = "closed"
		}
		idx[fc.ID] = ForumDiffIndexEntry{
			ID: fc.ID, Status: st, Kind: "new", Title: fc.Title,
			UpdatedAt: time.Now().Format("02.01.2006 15:04"),
		}
		if fc.Hash != "" {
			idx[strings.ToUpper(fc.Hash)] = idx[fc.ID]
		}
		changed = true
		return nil
	})
	return changed
}

func restoreForumDiffIndexFromBatches(rootDir string, idx map[string]ForumDiffIndexEntry) bool {
	migrateLegacyBatchesToBucketFiles(rootDir)
	return syncBucketFilesIntoIndex(rootDir, idx)
}

func finalizeTopicCardsStream(rootDir string) (total, closedCnt, skipCnt, batches int) {
	rawDir, dbDir := forumDiffRawDir(rootDir), forumDiffDBDir(rootDir)
	_ = os.MkdirAll(dbDir, 0o750)
	migrateLegacyBatchesToBucketFiles(rootDir)
	idx := loadForumDiffIndex(rootDir)
	_ = syncBucketFilesIntoIndex(rootDir, idx)

	entries, _ := os.ReadDir(rawDir)
	var jsonNames []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
			jsonNames = append(jsonNames, e.Name())
		}
	}
	sort.Strings(jsonNames)
	for _, name := range jsonNames {
		p := filepath.Join(rawDir, name)
		raw, rErr := os.ReadFile(p)
		if rErr != nil {
			continue
		}
		var fc FullTopicCard
		if json.Unmarshal(raw, &fc) != nil || fc.ID == "" {
			_ = os.Remove(p)
			continue
		}
		kind := idx[fc.ID].Kind
		if kind == "" {
			kind = "new"
		}
		st := "ok"
		if strings.TrimSpace(fc.Hash) == "" {
			if kind == "old" {
				fc.Status, st = "закрыта / без магнита", "closed"
				closedCnt++
			} else {
				fc.Status, st = "не раздача", "skip"
				skipCnt++
			}
		}
		if writeTopicBucketCard(rootDir, fc) == nil {
			idx[fc.ID] = ForumDiffIndexEntry{
				ID: fc.ID, Status: st, Kind: kind, Title: fc.Title,
				UpdatedAt: time.Now().Format("02.01.2006 15:04"),
			}
			if fc.Hash != "" {
				idx[strings.ToUpper(fc.Hash)] = idx[fc.ID]
			}
		}
		_ = os.Remove(p)
	}
	_ = saveForumDiffIndex(rootDir, idx)
	for k := range idx {
		if len(k) != 40 {
			total++
		}
	}
	return total, closedCnt, skipCnt, total
}
