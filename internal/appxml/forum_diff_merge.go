package appxml

import (
	"strconv"
	"strings"
)

func getTopicCardBytes(fc FullTopicCard) int64 {
	if fc.SizeBytes > 0 {
		return fc.SizeBytes
	}
	if f := strings.Fields(fc.Size); len(f) >= 2 {
		return parseTopicSizeBytes(f[0], f[1])
	}
	return 0
}

func isSlot6DesyncWithForumCard(fc FullTopicCard, r ForumGameRecord) bool {
	b6 := getTopicCardBytes(fc)
	if r.SizeBytes > 0 && b6 > 0 {
		diff := b6 - r.SizeBytes
		if diff < 0 {
			diff = -diff
		}
		if diff > r.SizeBytes/100+1024*1024 {
			return true
		}
	}
	return false
}

func detectForum4VsSlot6Desync(rootDir string, idx map[string]ForumDiffIndexEntry, forumRows []ForumGameRecord) bool {
	if len(idx) == 0 || len(forumRows) == 0 {
		return false
	}
	byID := make(map[string]ForumGameRecord, len(forumRows))
	for _, r := range forumRows {
		if r.ID > 0 {
			byID[strconv.Itoa(r.ID)] = r
		}
	}
	changed := false
	for k, ent := range idx {
		if len(k) == 40 || (ent.Status != "ok" && ent.Status != "closed") {
			continue
		}
		fr, ok := byID[k]
		if !ok {
			continue
		}
		if fc, fOk := readTopicBucketCard(rootDir, k); fOk && isSlot6DesyncWithForumCard(fc, fr) {
			delete(idx, k)
			if fc.Hash != "" {
				delete(idx, strings.ToUpper(fc.Hash))
			}
			changed = true
		}
	}
	return changed
}

func applyForumDiffDBToRows(rootDir string, rows []SearchHitRow) {
	if len(rows) == 0 {
		return
	}
	idx := loadForumDiffIndex(rootDir)
	if len(idx) == 0 {
		return
	}
	for i := range rows {
		if rows[i].ID <= 0 {
			continue
		}
		ent, ok := idx[strconv.Itoa(rows[i].ID)]
		if !ok || (ent.Status != "ok" && ent.Status != "closed") {
			continue
		}
		fc, fOk := readTopicBucketCard(rootDir, strconv.Itoa(rows[i].ID))
		if !fOk {
			continue
		}
		if fc.Title != "" {
			rows[i].Title = fc.Title
		}
		if fc.Forum != "" {
			rows[i].Forum = fc.Forum
		}
		if fc.Size != "" {
			rows[i].Size = fc.Size
		}
		if fc.Hash != "" {
			rows[i].Hash = fc.Hash
		}
		if fc.Author != "" {
			rows[i].Author = fc.Author
		}
		if fc.Status != "" {
			rows[i].Status = fc.Status
		}
		if fc.Seeders > 0 {
			rows[i].Seeders = fc.Seeders
		}
		if fc.Leechers > 0 {
			rows[i].Leechers = fc.Leechers
		}
		if rows[i].Source == "forum" {
			rows[i].Source = "both"
		}
		rows[i].InfoReady = true
		rows[i].InfoOld = false
	}
}
