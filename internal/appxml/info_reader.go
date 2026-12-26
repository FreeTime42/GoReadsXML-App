package appxml

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// TorrentInfoCard holds full metadata, file tree, old versions, and BBCode description for a single torrent.
type TorrentInfoCard struct {
	ID          string          `json:"id"`
	ForumID     string          `json:"forum_id"`
	Title       string          `json:"title"`
	Forum       string          `json:"forum"`
	Author      string          `json:"author,omitempty"`
	Status      string          `json:"status,omitempty"`
	Size        string          `json:"size"`
	Hash        string          `json:"hash"`
	TrackerURL  string          `json:"tracker_url"`
	MagnetURL   string          `json:"magnet_url"`
	RegDate     string          `json:"reg_date"`
	EditedAt    string          `json:"edited_at,omitempty"`
	ScrapedAt   string          `json:"scraped_at,omitempty"`
	Seeders     int             `json:"seeders,omitempty"`
	Leechers    int             `json:"leechers,omitempty"`
	Downloads   string          `json:"downloads,omitempty"`
	Content     string          `json:"content"`
	Files       []string        `json:"files"`
	FilesTotal  int             `json:"files_total"`
	OldVersions []TorrentOldVer `json:"old_versions"`
	FromArc     bool            `json:"from_arc"`
}

func fullCardToInfoCard(fc FullTopicCard) TorrentInfoCard {
	return TorrentInfoCard{
		ID: fc.ID, ForumID: fc.ForumID, Title: fc.Title, Forum: fc.Forum,
		Author: fc.Author, Status: fc.Status, Size: fc.Size, Hash: fc.Hash,
		TrackerURL: fc.TrackerURL, MagnetURL: fc.MagnetURL, RegDate: fc.RegDate,
		EditedAt: fc.EditedAt, ScrapedAt: fc.ScrapedAt, Seeders: fc.Seeders,
		Leechers: fc.Leechers, Downloads: fc.Downloads, Content: fc.Content, FromArc: true,
	}
}

func readSavedFullTopicCard(rootDir, idOrHash string) (TorrentInfoCard, bool) {
	dir := filepath.Join(rootDir, "local_data", "topic_cards")
	if raw, err := os.ReadFile(filepath.Join(dir, idOrHash+".json")); err == nil {
		var fc FullTopicCard
		if json.Unmarshal(raw, &fc) == nil && fc.ID != "" {
			return fullCardToInfoCard(fc), true
		}
	}
	return TorrentInfoCard{}, false
}

func forumArcRelPath(forum string) string {
	var segs []string
	for _, p := range splitForumSegments(forum) {
		if tr := sanitizeSliceName(strings.TrimSpace(p)); tr != "" {
			segs = append(segs, tr)
		}
	}
	return filepath.Join(segs...)
}

func sanitizeXMLBytes(raw []byte) []byte {
	out := make([]byte, 0, len(raw))
	for _, b := range raw {
		if b == 0x09 || b == 0x0A || b == 0x0D || b >= 0x20 {
			out = append(out, b)
		}
	}
	return out
}

func parseRawTorrentCard(rt RawTorrent, rawBlock []byte, fromArc bool) TorrentInfoCard {
	card := TorrentInfoCard{
		ID: rt.ID, Title: rt.Title, Forum: strings.ReplaceAll(rt.Forum, " - ", " > "),
		Size: formatBytesShort(rt.SizeBytes), Hash: strings.ToUpper(rt.Hash),
		RegDate: rt.RegisteredAt, FromArc: fromArc,
	}
	fillTorrentCardMeta(&card, rawBlock)
	return card
}

func scanArchiveForHash(ctx context.Context, xzPath, targetHash string, fromArc bool) (TorrentInfoCard, bool) {
	var found TorrentInfoCard
	ok := false
	scanCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	_ = FastScanRawBlocksFromXZ(scanCtx, xzPath, func(rt RawTorrent, rawBlock []byte, _ float64) error {
		if !strings.EqualFold(strings.TrimSpace(rt.Hash), targetHash) {
			return nil
		}
		found = parseRawTorrentCard(rt, rawBlock, fromArc)
		ok = true
		cancel()
		return context.Canceled
	})
	return found, ok
}

func readSlot3ArchiveCard(ctx context.Context, rootDir, cleanHash, forum string) (TorrentInfoCard, bool) {
	arcBase := filepath.Join(rootDir, "local_data", "xml", "archives")
	var rels []string
	if dRel := directSliceRelFromForum(forum); dRel != "" {
		rels = append(rels, dRel)
	}
	if fRel := forumArcRelPath(forum); fRel != "" && (len(rels) == 0 || fRel != rels[0]) {
		rels = append(rels, fRel)
	}
	for _, rel := range rels {
		candidates := []string{filepath.Join(arcBase, rel+".xml.xz")}
		if parts, err := filepath.Glob(filepath.Join(arcBase, rel+"_part*.xml.xz")); err == nil {
			candidates = append(candidates, parts...)
		}
		if subParts, err := filepath.Glob(filepath.Join(arcBase, rel, "*.xml.xz")); err == nil {
			candidates = append(candidates, subParts...)
		}
		if idx := strings.IndexByte(rel, filepath.Separator); idx > 0 {
			candidates = append(candidates, filepath.Join(arcBase, rel[:idx]+".xml.xz"))
		}
		for _, cand := range candidates {
			if _, err := os.Stat(cand); err == nil {
				if card, ok := scanArchiveForHash(ctx, cand, cleanHash, true); ok {
					return card, true
				}
			}
		}
	}
	arc := InspectPrimaryArchive(rootDir)
	if arc.Ready && arc.RelPath != "" {
		if card, ok := scanArchiveForHash(ctx, filepath.Join(rootDir, filepath.FromSlash(arc.RelPath)), cleanHash, false); ok {
			return card, true
		}
	}
	return TorrentInfoCard{}, false
}

// ReadTorrentInfoCard resolves a torrent card strictly by cascade priority: Slot 6 -> Slot 4 -> Slot 3 -> Slot 2.
func ReadTorrentInfoCard(ctx context.Context, rootDir, hash, forum string) (TorrentInfoCard, error) {
	if card, ok := ResolveTopicInfoCascade(ctx, rootDir, hash, forum); ok {
		return card, nil
	}
	return TorrentInfoCard{}, fmt.Errorf("раздача %q не найдена ни в одном из слотов (6 -> 4 -> 3 -> 2)", strings.TrimSpace(hash))
}
