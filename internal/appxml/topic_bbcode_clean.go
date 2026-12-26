package appxml

import (
	"html"
	"regexp"
	"strings"
)

var (
	reBBPostImg   = regexp.MustCompile(`(?is)<var[^>]+class="[^"]*postImg[^"]*"[^>]+title="([^"]+)"[^>]*>.*?</var>`)
	reBBSpHead    = regexp.MustCompile(`(?is)<div class="sp-head[^"]*"[^>]*><span>(.*?)</span></div>`)
	reBBSpBody    = regexp.MustCompile(`(?is)<div class="sp-body[^"]*"[^>]*>`)
	reBBPostBold  = regexp.MustCompile(`(?is)<(?:span class="post-b"|b)>(.*?)</(?:span|b)>`)
	reBBPostLink  = regexp.MustCompile(`(?is)<a[^>]+href="([^"]+)"[^>]*>(.*?)</a>`)
	reBBLineBreak = regexp.MustCompile(`(?is)<br\s*/?>`)
	reBBMultiNL   = regexp.MustCompile(`\n{3,}`)
)

func cleanPostBodyToBBCode(postHTML string) string {
	s := reBBPostImg.ReplaceAllString(postHTML, "\n[img]$1[/img]\n")
	s = reBBSpHead.ReplaceAllString(s, "\n[spoiler=$1]\n")
	s = reBBSpBody.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, `<div class="sp-wrap">`, "")
	s = strings.ReplaceAll(s, "</div></div>", "\n[/spoiler]\n")
	s = reBBPostBold.ReplaceAllString(s, "[b]$1[/b]")
	s = reBBPostLink.ReplaceAllString(s, "[url=$1]$2[/url]")
	s = reBBLineBreak.ReplaceAllString(s, "\n")
	s = reRawHTMLTags.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	lines := strings.Split(s, "\n")
	var out []string
	for _, ln := range lines {
		t := strings.TrimSpace(ln)
		if t != "" {
			out = append(out, t)
		}
	}
	res := strings.Join(out, "\n")
	return strings.TrimSpace(reBBMultiNL.ReplaceAllString(res, "\n\n"))
}
