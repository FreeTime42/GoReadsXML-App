package appxml

import "strings"

func enrichAndFilterForumRows(rootDir string, xmlRows []SearchHitRow, forumHits []ForumGameRecord, sortBy, srcFilter string) []SearchHitRow {
	merged := mergeXMLAndForumHits(xmlRows, forumHits)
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
			if extraForum := lookupForumCardsByIDs(rootDir, needMovedIDs); len(extraForum) > 0 {
				forumHits = append(forumHits, extraForum...)
				merged = mergeXMLAndForumHits(xmlRows, forumHits)
			}
		}
	}

	if srcFilter == "archive" || srcFilter == "forum" {
		filtered := make([]SearchHitRow, 0, len(merged))
		for _, row := range merged {
			if srcFilter == "archive" && (row.Source == "xml" || row.Source == "both") {
				filtered = append(filtered, row)
			} else if srcFilter == "forum" && (row.Source == "forum" || row.Source == "both") {
				filtered = append(filtered, row)
			}
		}
		merged = filtered
	}

	isOldSort := strings.HasPrefix(sortBy, "old")
	isStatSort := strings.HasPrefix(sortBy, "seeders_") || strings.HasPrefix(sortBy, "leechers_") || strings.HasPrefix(sortBy, "downloads_")
	if isOldSort || isStatSort {
		filtered := merged[:0]
		for _, row := range merged {
			switch {
			case isOldSort:
				if row.InfoOld {
					filtered = append(filtered, row)
				}
			case strings.HasPrefix(sortBy, "seeders_"):
				if row.Seeders > 0 {
					filtered = append(filtered, row)
				}
			case strings.HasPrefix(sortBy, "leechers_"):
				if row.Leechers > 0 {
					filtered = append(filtered, row)
				}
			case strings.HasPrefix(sortBy, "downloads_"):
				if row.Downloads > 0 {
					filtered = append(filtered, row)
				}
			}
		}
		merged = filtered
		sortUnifiedSearchHits(merged, sortBy)
	} else if sortBy != "" && sortBy != "default" {
		sortUnifiedSearchHits(merged, sortBy)
	}
	return merged
}
