package appxml

import (
	"html"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// ForumGameRecord holds one parsed topic card from raw forum HTML pages.
type ForumGameRecord struct {
	ID             int    `json:"id"`
	URL            string `json:"url"`
	DLURL          string `json:"dl_url,omitempty"`
	Status         string `json:"status,omitempty"`
	Title          string `json:"title"`
	Author         string `json:"author,omitempty"`
	AuthorID       int    `json:"author_id,omitempty"`
	Size           string `json:"size,omitempty"`
	SizeBytes      int64  `json:"size_bytes,omitempty"`
	Seeders        int    `json:"seeders"`
	Leechers       int    `json:"leechers"`
	Replies        int    `json:"replies"`
	Downloads      int    `json:"downloads"`
	LastPostAt     string `json:"last_post_at,omitempty"`
	LastPostAuthor string `json:"last_post_author,omitempty"`
	LastPostID     int    `json:"last_post_id,omitempty"`
	ForumID        int    `json:"forum_id,omitempty"`
	CatID          int    `json:"cat_id,omitempty"`
	Branch         string `json:"branch,omitempty"`
}

// ForumDBStatus reports the state of local_data/forum_cards for Slot 6.
type ForumDBStatus struct {
	Ready     bool    `json:"ready"`
	Count     int     `json:"count"`
	Files     int     `json:"files"`
	Buckets   int     `json:"buckets"`
	SizeMB    float64 `json:"size_mb"`
	UpdatedAt string  `json:"updated_at"`
	Error     string  `json:"error,omitempty"`
}

var (
	reCardTR         = regexp.MustCompile(`(?s)<tr\b[^>]*\bdata-topic_id="(\d+)"[^>]*>(.*?)</tr>`)
	reCardForumID    = regexp.MustCompile(`FORUM_ID\s*:\s*(\d+)`)
	reCardCatID      = regexp.MustCompile(`catId\s*:\s*(\d+)`)
	reCardStatus     = regexp.MustCompile(`<span[^>]*class="[^"]*tor-icon\s+([^"\s]+)[^"]*"`)
	reCardTitle      = regexp.MustCompile(`(?s)<a[^>]*id="tt-\d+"[^>]*>(.*?)</a>`)
	reCardAuthor     = regexp.MustCompile(`(?s)<div[^>]*class="[^"]*topicAuthor[^"]*"[^>]*>.*?<a[^>]*href="[^"]*u=(\d+)[^"]*"[^>]*>(.*?)</a>`)
	reCardDLSize     = regexp.MustCompile(`(?s)<a[^>]*href="dl\.php\?t=\d+"[^>]*>(.*?)</a>`)
	reCardSeeders    = regexp.MustCompile(`(?s)<span[^>]*class="[^"]*seedmed[^"]*"[^>]*>(.*?)</span>`)
	reCardLeechers   = regexp.MustCompile(`(?s)<span[^>]*class="[^"]*leechmed[^"]*"[^>]*>(.*?)</span>`)
	reCardReplies    = regexp.MustCompile(`(?s)<span[^>]*title="Ответов"[^>]*>(.*?)</span>`)
	reCardDownloads  = regexp.MustCompile(`(?s)<p[^>]*title="Торрент скачан"[^>]*>(.*?)</p>`)
	reCardLastPost   = regexp.MustCompile(`(?s)<td[^>]*class="[^"]*vf-col-last-post[^"]*"[^>]*>(.*?)</td>`)
	reCardPBlock     = regexp.MustCompile(`(?s)<p\b[^>]*>(.*?)</p>`)
	reCardLastAuthor = regexp.MustCompile(`(?s)<a[^>]*href="[^"]*viewprofile[^"]*"[^>]*>(.*?)</a>`)
	reCardLastPID    = regexp.MustCompile(`href="viewtopic\.php\?p=(\d+)`)
	reCardSizeParts  = regexp.MustCompile(`^(\d+(?:[.,]\d+)?)\s*(B|KB|MB|GB|TB)\z`)
	reCardDigitsOnly = regexp.MustCompile(`[^\d]`)
)

func cleanHTMLText(s string) string {
	noTags := reHTMLTags.ReplaceAllString(s, " ")
	unesc := html.UnescapeString(noTags)
	unesc = strings.ReplaceAll(unesc, "\u00a0", " ")
	return strings.Join(strings.Fields(unesc), " ")
}

func parseCardInt(s string) int {
	digits := reCardDigitsOnly.ReplaceAllString(cleanHTMLText(s), "")
	if digits == "" {
		return 0
	}
	v, _ := strconv.Atoi(digits)
	return v
}

func parseTopicSizeBytes(numStr, unit string) int64 {
	v, err := strconv.ParseFloat(strings.ReplaceAll(numStr, ",", "."), 64)
	if err != nil {
		return 0
	}
	switch strings.ToUpper(unit) {
	case "KB":
		return int64(v * 1024)
	case "MB":
		return int64(v * 1024 * 1024)
	case "GB":
		return int64(v * 1024 * 1024 * 1024)
	case "TB":
		return int64(v * 1024 * 1024 * 1024 * 1024)
	default:
		return int64(v)
	}
}

func parseTopicsFromFile(filePath, branchPath string) []ForumGameRecord {
	rawBytes, err := os.ReadFile(filePath) // #nosec G304
	if err != nil {
		return nil
	}
	raw := string(rawBytes)
	forumID, catID := 0, 0
	if m := reCardForumID.FindStringSubmatch(raw); len(m) == 2 {
		forumID, _ = strconv.Atoi(m[1])
	}
	if m := reCardCatID.FindStringSubmatch(raw); len(m) == 2 {
		catID, _ = strconv.Atoi(m[1])
	}

	matches := reCardTR.FindAllStringSubmatch(raw, -1)
	if len(matches) == 0 {
		return nil
	}

	out := make([]ForumGameRecord, 0, len(matches))
	for _, m := range matches {
		if len(m) < 3 {
			continue
		}
		topicID, err := strconv.Atoi(m[1])
		if err != nil || topicID <= 0 {
			continue
		}
		rowHTML := m[2]

		title := ""
		if tm := reCardTitle.FindStringSubmatch(rowHTML); len(tm) == 2 {
			title = cleanHTMLText(tm[1])
		}
		if title == "" {
			continue
		}

		status := ""
		if sm := reCardStatus.FindStringSubmatch(rowHTML); len(sm) == 2 {
			status = strings.TrimSpace(sm[1])
		}

		author := ""
		authorID := 0
		if am := reCardAuthor.FindStringSubmatch(rowHTML); len(am) == 3 {
			authorID, _ = strconv.Atoi(am[1])
			author = cleanHTMLText(am[2])
		}

		sizeStr := ""
		var sizeBytes int64
		if dm := reCardDLSize.FindStringSubmatch(rowHTML); len(dm) == 2 {
			cleanSz := cleanHTMLText(dm[1])
			if sp := reCardSizeParts.FindStringSubmatch(cleanSz); len(sp) == 3 {
				sizeStr = sp[1] + " " + strings.ToUpper(sp[2])
				sizeBytes = parseTopicSizeBytes(sp[1], sp[2])
			}
		}

		seeders := 0
		if sm := reCardSeeders.FindStringSubmatch(rowHTML); len(sm) == 2 {
			seeders = parseCardInt(sm[1])
		}
		leechers := 0
		if lm := reCardLeechers.FindStringSubmatch(rowHTML); len(lm) == 2 {
			leechers = parseCardInt(lm[1])
		}
		replies := 0
		if rm := reCardReplies.FindStringSubmatch(rowHTML); len(rm) == 2 {
			replies = parseCardInt(rm[1])
		}
		downloads := 0
		if dm := reCardDownloads.FindStringSubmatch(rowHTML); len(dm) == 2 {
			downloads = parseCardInt(dm[1])
		}

		lastPostAt := ""
		lastPostAuthor := ""
		lastPostID := 0
		if lpm := reCardLastPost.FindStringSubmatch(rowHTML); len(lpm) == 2 {
			lpHTML := lpm[1]
			pBlocks := reCardPBlock.FindAllStringSubmatch(lpHTML, -1)
			if len(pBlocks) >= 1 {
				lastPostAt = cleanHTMLText(pBlocks[0][1])
			}
			if len(pBlocks) >= 2 {
				if lam := reCardLastAuthor.FindStringSubmatch(pBlocks[1][1]); len(lam) == 2 {
					lastPostAuthor = cleanHTMLText(lam[1])
				}
				if pidm := reCardLastPID.FindStringSubmatch(pBlocks[1][1]); len(pidm) == 2 {
					lastPostID, _ = strconv.Atoi(pidm[1])
				}
			}
		}

		idStr := strconv.Itoa(topicID)
		out = append(out, ForumGameRecord{
			ID:             topicID,
			URL:            "https://rutracker.org/forum/viewtopic.php?t=" + idStr,
			DLURL:          "https://rutracker.org/forum/dl.php?t=" + idStr,
			Status:         status,
			Title:          title,
			Author:         author,
			AuthorID:       authorID,
			Size:           sizeStr,
			SizeBytes:      sizeBytes,
			Seeders:        seeders,
			Leechers:       leechers,
			Replies:        replies,
			Downloads:      downloads,
			LastPostAt:     lastPostAt,
			LastPostAuthor: lastPostAuthor,
			LastPostID:     lastPostID,
			ForumID:        forumID,
			CatID:          catID,
			Branch:         branchPath,
		})
	}
	return out
}
