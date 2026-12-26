package appxml

import (
	"html"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// FullTopicCard holds full clean metadata, activity stats, status, and BBCode post body extracted from viewtopic HTML.
type FullTopicCard struct {
	ID         string `json:"id"`
	ForumID    string `json:"forum_id"`
	Forum      string `json:"forum"`
	Title      string `json:"title"`
	Author     string `json:"author"`
	Status     string `json:"status"`
	Size       string `json:"size"`
	SizeBytes  int64  `json:"size_bytes,omitempty"`
	Hash       string `json:"hash"`
	TrackerURL string `json:"tracker_url"`
	MagnetURL  string `json:"magnet_url"`
	RegDate    string `json:"reg_date"`
	EditedAt   string `json:"edited_at"`
	ScrapedAt  string `json:"scraped_at"`
	Seeders    int    `json:"seeders"`
	Leechers   int    `json:"leechers"`
	Downloads  string `json:"downloads"`
	Content    string `json:"content"`
}

var (
	reRawTopicCanon = regexp.MustCompile(`(?i)viewtopic\.php\?t=(\d+)`)
	reRawNavBlock   = regexp.MustCompile(`(?is)<td class="nav[^"]*"[^>]*>(.*?)</td>`)
	reRawForumCrumb = regexp.MustCompile(`(?is)viewforum\.php\?f=(\d+)[^>]*>([^<]+)</a>`)
	reRawTitle      = regexp.MustCompile(`(?is)<a[^>]+id="topic-title"[^>]*>(.*?)</a>`)
	reRawAuthor     = regexp.MustCompile(`(?is)<p class="nick[^"]*"[^>]*>(.*?)</p>`)
	reRawStatus     = regexp.MustCompile(`(?is)<span id="tor-status-resp"[^>]*>(.*?)</span>`)
	reRawSize       = regexp.MustCompile(`(?is)<span id="tor-size-humn"[^>]*>(.*?)</span>`)
	reRawSizeBytes  = regexp.MustCompile(`(?i)\(\s*([\d\s,\.]+)\s*(?:Bytes|байт)\s*\)`)
	reRawMagnet     = regexp.MustCompile(`(?i)magnet:\?xt=urn:btih:([a-f0-9]{40})[^"'\s<]*`)
	reRawRegDate    = regexp.MustCompile(`(?is)Зарегистрирован:.*?<li>([^<]+)</li>`)
	reRawEdited     = regexp.MustCompile(`(?is)Последний раз редактировалось:\s*([^<,]+)`)
	reRawSeed       = regexp.MustCompile(`(?is)class="seed[^"]*"[^>]*>.*?<b>(\d+)</b>`)
	reRawLeech      = regexp.MustCompile(`(?is)class="leech[^"]*"[^>]*>.*?<b>(\d+)</b>`)
	reRawDown       = regexp.MustCompile(`(?is)Скачан:\s*([^<]+)<`)
	reRawFirstPost  = regexp.MustCompile(`(?is)<div class="post_body"[^>]*>(.*?)<div class="clear"`)
	reRawHTMLTags   = regexp.MustCompile(`(?is)<[^>]+>`)
)

func stripTagsClean(s string) string {
	return strings.TrimSpace(html.UnescapeString(reRawHTMLTags.ReplaceAllString(s, "")))
}

func extractExactTopicBytes(rawHTML, sizeText string) int64 {
	if m := reRawSizeBytes.FindStringSubmatch(rawHTML); len(m) >= 2 {
		digits := strings.NewReplacer(" ", "", "\u00a0", "", ",", "", ".", "").Replace(m[1])
		if v, err := strconv.ParseInt(digits, 10, 64); err == nil && v > 0 {
			return v
		}
	}
	if f := strings.Fields(sizeText); len(f) >= 2 {
		return parseTopicSizeBytes(f[0], f[1])
	}
	return 0
}

func isValidRuTrackerTopicHTML(rawHTML, expectedID string) bool {
	if len(rawHTML) < 1200 || !strings.Contains(rawHTML, "rutracker.org") {
		return false
	}
	if expectedID != "" && !strings.Contains(rawHTML, "viewtopic.php?t="+expectedID) {
		return false
	}
	return strings.Contains(rawHTML, `id="topic-title"`) || strings.Contains(rawHTML, `class="post_body"`) || strings.Contains(rawHTML, "Тема не найдена")
}

func parseTopicRawHTMLForID(rawHTML, expectedID string) (FullTopicCard, bool) {
	tid := strings.TrimSpace(expectedID)
	if tid == "" {
		if m := reRawTopicCanon.FindStringSubmatch(rawHTML); len(m) >= 2 {
			tid = m[1]
		}
	}
	if tid == "" || !isValidRuTrackerTopicHTML(rawHTML, tid) {
		return FullTopicCard{}, false
	}
	c := FullTopicCard{ID: tid, ScrapedAt: time.Now().Format("02.01.2006 15:04:05")}
	if strings.Contains(rawHTML, "Тема не найдена") || strings.Contains(rawHTML, "Темы не существует") {
		c.Status, c.Title = "удалена", "Тема #"+tid+" удалена"
		return c, true
	}
	if nav := reRawNavBlock.FindStringSubmatch(rawHTML); len(nav) >= 2 {
		var crumbs []string
		for _, m := range reRawForumCrumb.FindAllStringSubmatch(nav[1], -1) {
			c.ForumID = m[1]
			if t := stripTagsClean(m[2]); t != "" && !strings.Contains(t, "Список форумов") {
				crumbs = append(crumbs, t)
			}
		}
		c.Forum = strings.Join(crumbs, " > ")
	}
	if m := reRawTitle.FindStringSubmatch(rawHTML); len(m) >= 2 {
		c.Title = stripTagsClean(m[1])
	}
	if m := reRawAuthor.FindStringSubmatch(rawHTML); len(m) >= 2 {
		c.Author = stripTagsClean(m[1])
	}
	if m := reRawStatus.FindStringSubmatch(rawHTML); len(m) >= 2 {
		c.Status = stripTagsClean(m[1])
	}
	if m := reRawSize.FindStringSubmatch(rawHTML); len(m) >= 2 {
		c.Size = stripTagsClean(m[1])
	}
	c.SizeBytes = extractExactTopicBytes(rawHTML, c.Size)
	if m := reRawRegDate.FindStringSubmatch(rawHTML); len(m) >= 2 {
		c.RegDate = stripTagsClean(m[1])
	}
	if m := reRawEdited.FindStringSubmatch(rawHTML); len(m) >= 2 {
		c.EditedAt = stripTagsClean(m[1])
	}
	if m := reRawDown.FindStringSubmatch(rawHTML); len(m) >= 2 {
		c.Downloads = stripTagsClean(m[1])
	}
	if m := reRawSeed.FindStringSubmatch(rawHTML); len(m) >= 2 {
		c.Seeders, _ = strconv.Atoi(m[1])
	}
	if m := reRawLeech.FindStringSubmatch(rawHTML); len(m) >= 2 {
		c.Leechers, _ = strconv.Atoi(m[1])
	}
	if m := reRawMagnet.FindStringSubmatch(rawHTML); len(m) >= 2 {
		c.Hash = strings.ToUpper(m[1])
		c.TrackerURL = buildRuTrackerAnnounce("")
		c.MagnetURL = buildFullMagnetURL(c.Hash, c.Title, c.TrackerURL)
	}
	if m := reRawFirstPost.FindStringSubmatch(rawHTML); len(m) >= 2 {
		c.Content = cleanPostBodyToBBCode(m[1])
	}
	return c, c.Title != ""
}
