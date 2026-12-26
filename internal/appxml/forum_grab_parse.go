package appxml

import (
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
)

var (
	reHTMLPageOf     = regexp.MustCompile(`Страница\s*(?:<b>)?\s*(\d+)\s*(?:</b>)?\s*из\s*(?:<b>)?\s*(\d+)\s*(?:</b>)?`)
	reHTMLNavTop     = regexp.MustCompile(`(?s)<td[^>]*class="[^"]*nav-top[^"]*"[^>]*>(.*?)</td>`)
	reHTMLNavGeneric = regexp.MustCompile(`(?s)<td[^>]*class="[^"]*\bnav\b[^"]*"[^>]*>(.*?)</td>`)
	reHTMLAnchor     = regexp.MustCompile(`(?s)<a\b[^>]*>(.*?)</a>`)
	reHTMLTags       = regexp.MustCompile(`<[^>]+>`)
)

func stripHTMLInline(s string) string {
	clean := reHTMLTags.ReplaceAllString(s, " ")
	clean = html.UnescapeString(clean)
	return strings.Join(strings.Fields(clean), " ")
}

func validateForumPage(raw string) error {
	low := strings.ToLower(raw)
	if !strings.Contains(low, "<html") || !strings.Contains(low, "</html>") {
		return fmt.Errorf("исходный код страницы не догрузился (нет </html>)")
	}
	hasForum := strings.Contains(low, "viewforum.php") || strings.Contains(low, "vf-table")
	hasTopics := strings.Contains(low, "data-topic_id=") || strings.Contains(low, "topicsep")
	if !hasForum || !hasTopics {
		return fmt.Errorf("исходный код не похож на страницу списка тем форума (view-source)")
	}
	return nil
}

func extractBreadcrumbsFromHTMLBlock(block string) []string {
	matches := reHTMLAnchor.FindAllStringSubmatch(block, -1)
	var crumbs []string
	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		seg := stripHTMLInline(m[1])
		if seg == "" || seg == "Главная" {
			continue
		}
		crumbs = append(crumbs, seg)
	}
	return crumbs
}

func extractBreadcrumbs(lines []string) []string {
	full := strings.Join(lines, "\n")
	if m := reHTMLNavTop.FindStringSubmatch(full); len(m) >= 2 {
		if crumbs := extractBreadcrumbsFromHTMLBlock(m[1]); len(crumbs) > 0 {
			return crumbs
		}
	}
	for _, m := range reHTMLNavGeneric.FindAllStringSubmatch(full, -1) {
		if len(m) >= 2 {
			if crumbs := extractBreadcrumbsFromHTMLBlock(m[1]); len(crumbs) > 0 {
				return crumbs
			}
		}
	}
	return nil
}

func detectPageNumbers(raw string) (int, int) {
	if m := reHTMLPageOf.FindStringSubmatch(raw); len(m) == 3 {
		cur, _ := strconv.Atoi(m[1])
		tot, _ := strconv.Atoi(m[2])
		if cur >= 1 && tot >= cur {
			return cur, tot
		}
	}
	low := strings.ToLower(raw)
	if strings.Contains(low, "<html") && strings.Contains(low, "</html>") && strings.Contains(low, "viewforum.php") {
		return 1, 1
	}
	return 0, 0
}
