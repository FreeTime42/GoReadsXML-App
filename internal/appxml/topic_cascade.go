package appxml

import (
	"context"
	"strconv"
	"strings"
)

func fillMissingFromLowerCard(dst *TorrentInfoCard, low TorrentInfoCard) {
	if dst.ID == "" {
		dst.ID = low.ID
	}
	if dst.ForumID == "" {
		dst.ForumID = low.ForumID
	}
	if dst.Title == "" {
		dst.Title = low.Title
	}
	if dst.Forum == "" {
		dst.Forum = low.Forum
	}
	if dst.Author == "" {
		dst.Author = low.Author
	}
	if dst.Size == "" {
		dst.Size = low.Size
	}
	if dst.Hash == "" {
		dst.Hash = low.Hash
	}
	if dst.TrackerURL == "" {
		dst.TrackerURL = low.TrackerURL
	}
	if dst.MagnetURL == "" {
		dst.MagnetURL = low.MagnetURL
	}
	if dst.RegDate == "" {
		dst.RegDate = low.RegDate
	}
	if dst.Content == "" {
		dst.Content = low.Content
	}
	if len(dst.Files) == 0 && len(low.Files) > 0 {
		dst.Files, dst.FilesTotal = low.Files, low.FilesTotal
	}
}

func buildCardFromSlot4Forum(rootDir, idOrHash string) (TorrentInfoCard, bool) {
	idNum, err := strconv.Atoi(strings.TrimSpace(idOrHash))
	if err != nil || idNum <= 0 {
		return TorrentInfoCard{}, false
	}
	recs := lookupForumCardsByIDs(rootDir, map[int]bool{idNum: true})
	if len(recs) == 0 {
		return TorrentInfoCard{}, false
	}
	fc := recs[0]
	return TorrentInfoCard{
		ID: strconv.Itoa(fc.ID), ForumID: strconv.Itoa(fc.ForumID), Title: fc.Title,
		Forum: fc.Branch, Author: fc.Author, Status: fc.Status, Size: fc.Size, RegDate: fc.LastPostAt,
		Seeders: fc.Seeders, Leechers: fc.Leechers, Downloads: strconv.Itoa(fc.Downloads),
		TrackerURL: "https://rutracker.org/forum/viewtopic.php?t=" + strconv.Itoa(fc.ID), FromArc: true,
	}, true
}

func buildCardFromSlot2Index(rootDir, idOrHash, forum string) (TorrentInfoCard, bool) {
	idNum, err := strconv.Atoi(strings.TrimSpace(idOrHash))
	if err != nil || idNum <= 0 {
		return TorrentInfoCard{}, false
	}
	var scopes []string
	if strings.TrimSpace(forum) != "" {
		scopes = []string{forum}
	}
	rows, _, _, _ := SearchInXMLBase(rootDir, strconv.Itoa(idNum), scopes, 5, "relevance")
	for _, r := range rows {
		if r.ID == idNum {
			return TorrentInfoCard{
				ID: strconv.Itoa(r.ID), Title: r.Title, Forum: r.Forum, Size: r.Size, Hash: r.Hash,
				TrackerURL: "https://rutracker.org/forum/viewtopic.php?t=" + strconv.Itoa(r.ID), FromArc: true,
			}, true
		}
	}
	return TorrentInfoCard{}, false
}

// ResolveTopicInfoCascade resolves a topic card strictly by priority: Slot 6 -> Slot 4 -> Slot 3 -> Slot 2.
func ResolveTopicInfoCascade(ctx context.Context, rootDir, idOrHash, forum string) (TorrentInfoCard, bool) {
	clean := strings.TrimSpace(idOrHash)
	if clean == "" {
		return TorrentInfoCard{}, false
	}
	var out TorrentInfoCard
	hasTop := false
	if c6, ok := readCardFromDiffIndex(rootDir, clean); ok {
		out, hasTop = c6, true
	} else if c6Old, ok := readSavedFullTopicCard(rootDir, clean); ok {
		out, hasTop = c6Old, true
	}
	if c4, ok := buildCardFromSlot4Forum(rootDir, clean); ok {
		if !hasTop {
			out, hasTop = c4, true
		} else {
			fillMissingFromLowerCard(&out, c4)
		}
	}
	if (!hasTop || out.Hash == "") && clean != "" {
		if c2, ok := buildCardFromSlot2Index(rootDir, clean, forum); ok {
			if !hasTop {
				out, hasTop = c2, true
			} else {
				fillMissingFromLowerCard(&out, c2)
			}
		}
	}
	lookupHash := out.Hash
	if lookupHash == "" && len(clean) == 40 {
		lookupHash = clean
	}
	targetForum := out.Forum
	if targetForum == "" {
		targetForum = forum
	}
	if lookupHash != "" && (!hasTop || out.Content == "" || len(out.Files) == 0) {
		if c3, ok := readSlot3ArchiveCard(ctx, rootDir, lookupHash, targetForum); ok {
			if !hasTop {
				out, hasTop = c3, true
			} else {
				fillMissingFromLowerCard(&out, c3)
			}
		}
	}
	return out, hasTop
}
