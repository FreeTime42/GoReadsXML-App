package appxml

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type browserPageKind string

const (
	pageKindUnknown      browserPageKind = "unknown"
	pageKindForumSection browserPageKind = "forum_section"
	pageKindForumTopic   browserPageKind = "forum_topic"
	pageKindOtherSite    browserPageKind = "other"
)

type browserPageState struct {
	RawURL       string
	CleanURL     string
	IsViewSource bool
	Kind         browserPageKind
	ForumID      string
	TopicID      string
	Sort         string
	Order        string
	StartOffset  int
}

func (s browserPageState) ModeLabel() string {
	if s.IsViewSource {
		return "исходный код (view-source)"
	}
	return "обычный режим форума"
}

func parseBrowserAddress(raw string) browserPageState {
	trimmed := strings.TrimSpace(raw)
	st := browserPageState{
		RawURL: trimmed,
		Kind:   pageKindUnknown,
	}
	if strings.HasPrefix(strings.ToLower(trimmed), "view-source:") {
		st.IsViewSource = true
		st.CleanURL = strings.TrimSpace(trimmed[len("view-source:"):])
	} else {
		st.CleanURL = trimmed
	}
	u, err := url.Parse(st.CleanURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return st
	}
	lowPath := strings.ToLower(u.Path)
	q := u.Query()
	switch {
	case strings.Contains(lowPath, "/forum/viewforum.php"):
		st.Kind = pageKindForumSection
		st.ForumID = strings.TrimSpace(q.Get("f"))
		st.Sort = strings.TrimSpace(q.Get("sort"))
		st.Order = strings.TrimSpace(q.Get("order"))
		if off, err := strconv.Atoi(strings.TrimSpace(q.Get("start"))); err == nil && off >= 0 {
			st.StartOffset = off
		}
	case strings.Contains(lowPath, "/forum/viewtopic.php"):
		st.Kind = pageKindForumTopic
		st.TopicID = strings.TrimSpace(q.Get("t"))
		if off, err := strconv.Atoi(strings.TrimSpace(q.Get("start"))); err == nil && off >= 0 {
			st.StartOffset = off
		}
	default:
		st.Kind = pageKindOtherSite
	}
	return st
}

func waitNavKeysRelease() {
	deadline := time.Now().Add(1500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if !hasCtrlOrAltModifier() &&
			!isKeyDown(vkLeft) && !isKeyDown(vkRight) && !isKeyDown(vkUp) && !isKeyDown(vkDown) &&
			!isKeyDown(vkKeyA) && !isKeyDown(vkKeyD) && !isKeyDown(vkKeyW) && !isKeyDown(vkKeyS) {
			time.Sleep(60 * time.Millisecond)
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// inspectBrowserState reads the browser address bar via F6 -> Ctrl+C and classifies the current page before taking any action.
func inspectBrowserState() (browserPageState, bool) {
	waitNavKeysRelease()
	var raw string
	for attempt := 0; attempt < 2; attempt++ {
		_ = SetWindowsClipboardText("")
		pressKey(vkF6)
		if !sleepWithEsc(160 * time.Millisecond) {
			return browserPageState{}, false
		}
		pressCombo(vkControl, vkKeyC)
		if !sleepWithEsc(160 * time.Millisecond) {
			return browserPageState{}, false
		}
		pressKey(vkF6)
		_ = sleepWithEsc(90 * time.Millisecond)

		raw = strings.TrimSpace(ReadWindowsClipboardText())
		if raw != "" {
			break
		}
	}
	st := parseBrowserAddress(raw)
	if st.Kind == pageKindUnknown {
		return st, false
	}
	return st, true
}

type sessionVisitedEntry struct {
	Crumbs     []string
	CurPage    int
	TotalPages int
}

var sessionVisitedPages = make(map[string]sessionVisitedEntry)

func normalizeForumPageKey(st browserPageState) string {
	if st.Kind != pageKindForumSection || st.ForumID == "" {
		return ""
	}
	return fmt.Sprintf("f=%s&sort=%s&order=%s&start=%d", st.ForumID, st.Sort, st.Order, st.StartOffset)
}

func rememberCapturedPage(cleanURL string, crumbs []string, curPage, totalPages int) {
	st := parseBrowserAddress(cleanURL)
	if key := normalizeForumPageKey(st); key != "" {
		sessionVisitedPages[key] = sessionVisitedEntry{
			Crumbs:     append([]string(nil), crumbs...),
			CurPage:    curPage,
			TotalPages: totalPages,
		}
	}
}

func getRememberedCapturedPage(st browserPageState) (sessionVisitedEntry, bool) {
	key := normalizeForumPageKey(st)
	if key == "" {
		return sessionVisitedEntry{}, false
	}
	entry, ok := sessionVisitedPages[key]
	return entry, ok
}

type sessionBranchInfo struct {
	Crumbs     []string
	TotalPages int
}

var sessionBranchMeta = make(map[string]sessionBranchInfo)

func parsePlainPageOfLine(line string) (int, int, bool) {
	low := strings.ToLower(line)
	idx := strings.Index(low, "страница ")
	if idx < 0 {
		return 0, 0, false
	}
	rest := strings.Fields(low[idx+len("страница "):])
	if len(rest) >= 3 && rest[1] == "из" {
		c, e1 := strconv.Atoi(strings.TrimRight(rest[0], ".,;:"))
		t, e2 := strconv.Atoi(strings.TrimRight(rest[2], ".,;:"))
		if e1 == nil && e2 == nil && c >= 1 && t >= c {
			return c, t, true
		}
	}
	return 0, 0, false
}

func parseVisualForumPageInfo(plainText string, fallbackCurPage int) ([]string, int, int, bool) {
	var crumbs []string
	curPage := fallbackCurPage
	totalPages := 0
	hasTopicTable := false

	for _, rawLine := range strings.Split(plainText, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		if strings.Contains(line, "ТЕМЫ") && strings.Contains(line, "Автор") {
			hasTopicTable = true
		}
		if len(crumbs) == 0 && strings.Contains(line, "»") {
			parts := strings.Split(line, "»")
			var cleaned []string
			for _, p := range parts {
				seg := strings.TrimSpace(p)
				if seg != "" && seg != "Главная" && seg != "Список форумов" {
					cleaned = append(cleaned, seg)
				}
			}
			if len(cleaned) >= 2 {
				crumbs = cleaned
			}
		}
		if c, t, ok := parsePlainPageOfLine(line); ok {
			curPage = c
			totalPages = t
		}
		if totalPages == 0 && strings.HasPrefix(line, "Страницы") && strings.Contains(line, ":") {
			idx := strings.Index(line, ":")
			tail := line[idx+1:]
			maxNum := 0
			for _, tok := range strings.FieldsFunc(tail, func(r rune) bool {
				return r < '0' || r > '9'
			}) {
				if n, err := strconv.Atoi(tok); err == nil && n > maxNum {
					maxNum = n
				}
			}
			if maxNum >= 1 {
				totalPages = maxNum
			}
		}
	}

	if totalPages == 0 && fallbackCurPage == 1 && len(crumbs) >= 2 && hasTopicTable {
		totalPages = 1
	}

	if totalPages > 0 && curPage >= 1 && curPage <= totalPages {
		return crumbs, curPage, totalPages, true
	}
	return crumbs, curPage, totalPages, false
}

// resolveCurrentSectionPageMeta determines (crumbs, curPage, totalPages) from session cache or plain visual text without entering view-source.
func resolveCurrentSectionPageMeta(st browserPageState) ([]string, int, int, bool) {
	expectedCur := (st.StartOffset / 50) + 1
	if entry, hit := getRememberedCapturedPage(st); hit && entry.TotalPages > 0 {
		return entry.Crumbs, entry.CurPage, entry.TotalPages, true
	}
	if bInfo, ok := sessionBranchMeta[st.ForumID]; ok && bInfo.TotalPages > 0 && expectedCur <= bInfo.TotalPages {
		return bInfo.Crumbs, expectedCur, bInfo.TotalPages, true
	}
	if !st.IsViewSource {
		if plain, ok := grabBrowserPageText(); ok && plain != "" {
			if crumbs, cur, tot, parsed := parseVisualForumPageInfo(plain, expectedCur); parsed {
				if st.ForumID != "" {
					sessionBranchMeta[st.ForumID] = sessionBranchInfo{Crumbs: crumbs, TotalPages: tot}
				}
				return crumbs, cur, tot, true
			}
		}
	}
	return nil, expectedCur, 0, false
}
