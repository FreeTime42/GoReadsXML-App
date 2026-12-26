package appxml

import (
	"fmt"
	"strings"
)

// RawTorrent holds one parsed <torrent> entry from the compressed XML dump.
type RawTorrent struct {
	ID           string
	SizeBytes    int64
	RegisteredAt string
	Title        string
	Forum        string
	Hash         string
	Deleted      bool
}

// CategoryStat summarizes a category or branch node on the XML tab.
type CategoryStat struct {
	Name            string   `json:"name"`
	Path            []string `json:"path"`
	Count           int      `json:"count"`
	SubCount        int      `json:"sub_count"`
	HasInfo         bool     `json:"has_info"`
	InfoDone        int      `json:"info_done"`
	InfoTotal       int      `json:"info_total"`
	InfoState       string   `json:"info_state"`
	ForumSavedPages int      `json:"forum_saved_pages,omitempty"`
	ForumTotalPages int      `json:"forum_total_pages,omitempty"`
	ForumCheckedAt  string   `json:"forum_checked_at,omitempty"`
}

type forumBranchAgg struct {
	Parts   []string `json:"p"`
	Count   int      `json:"c"`
	ForumID string   `json:"id,omitempty"`
}

type catsTreePayload struct {
	UpdatedAt     string           `json:"updated_at"`
	SourceArchive string           `json:"source_archive,omitempty"`
	Total         int              `json:"total"`
	Branches      []forumBranchAgg `json:"branches"`
}

// IndexStatus reports the current state of slices, RAM warmup cache, and background scanning.
type IndexStatus struct {
	Ready       bool    `json:"ready"`
	Running     bool    `json:"running"`
	Paused      bool    `json:"paused"`
	Mode        string  `json:"mode,omitempty"`
	CacheMB     float64 `json:"cache_mb"`
	LastDur     string  `json:"last_dur,omitempty"`
	WorkSec     int     `json:"work_sec"`
	Percent     float64 `json:"percent"`
	Message     string  `json:"message"`
	Total       int     `json:"total"`
	SlicesCount int     `json:"slices_count"`
	SizeMB      float64 `json:"size_mb"`
	UpdatedAt   string  `json:"updated_at"`
	Error       string  `json:"error,omitempty"`
}

func stripCDATA(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "<![CDATA[")
	s = strings.TrimSuffix(s, "]]>")
	return strings.TrimSpace(s)
}

func sanitizeSliceName(s string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(s) {
		switch r {
		case '<', '>', ':', '"', '/', '\\', '|', '?', '*':
			b.WriteByte('_')
		default:
			if r >= 32 {
				b.WriteRune(r)
			}
		}
	}
	res := strings.Trim(b.String(), ". ")
	if res == "" {
		return "NoCat"
	}
	return res
}

func formatDurationRU(sec int) string {
	if sec < 0 {
		sec = 0
	}
	if sec < 60 {
		return fmt.Sprintf("%dс", sec)
	}
	return fmt.Sprintf("%dм %02dс", sec/60, sec%60)
}
