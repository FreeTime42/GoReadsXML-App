package appxml

import (
	"fmt"
	"strings"
	"time"
)

type forumSessionStats struct {
	added   int
	updated int
	games   int
	missed  []missedForumPage
}

func printForum2In1Outcome(now string, res Forum2In1Outcome, st *forumSessionStats) {
	_ = now
	if st != nil {
		if res.Save.Overwritten {
			st.updated++
		} else {
			st.added++
		}
		st.games += res.DBAdded
	}
	recordConsolePageOutcome(res.Save.BranchRel, res.Save.PageNum, res.Save.TotalPages, res.DBAdded, res.DBUpdated, res.DBTotal)
}

func matchBranchSuffix(crumbs []string, expectedParts []string) bool {
	if len(expectedParts) == 0 {
		return true
	}
	wantLast := strings.TrimSpace(expectedParts[len(expectedParts)-1])
	gotLast := strings.TrimSpace(crumbs[len(crumbs)-1])
	return strings.EqualFold(wantLast, gotLast)
}

func waitLoadedForumPage(targetURL string, expectedPage int, expectedParts []string, prevText string) (string, bool, error) {
	for attempt := 1; attempt <= 3; attempt++ {
		if !navigateBrowserToURL(targetURL) || !sleepWithEsc(1300*time.Millisecond) {
			return "", false, nil
		}
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			snapText, ok := grabBrowserPageText()
			if !ok {
				return "", false, nil
			}
			if snapText != "" && snapText != prevText {
				if pCrumbs, pCur, _, pErr := parseForumPageLabels(snapText); pErr == nil && pCur == expectedPage && matchBranchSuffix(pCrumbs, expectedParts) {
					return snapText, true, nil
				}
			}
			if !sleepWithEsc(450 * time.Millisecond) {
				return "", false, nil
			}
		}
		if attempt < 3 {
			updateConsoleProgress(fmt.Sprintf("Ожидание стр. %d (попытка #%d/3)...", expectedPage, attempt+1), "")
		}
	}
	return "", true, fmt.Errorf("страница %d не прогрузилась за 3 попытки по 5 сек", expectedPage)
}

func runSingleBranchByURL(root, baseURL, label string, expectedParts []string, prevText string, st *forumSessionStats) (string, bool) {
	updateConsoleProgress("Загрузка стр. 1...", label)
	firstText, keepGoing, err := waitLoadedForumPage(buildForumPageURL(baseURL, 1), 1, expectedParts, prevText)
	if !keepGoing {
		return ReadWindowsClipboardText(), false
	}
	if err != nil {
		updateConsoleProgress(fmt.Sprintf("Пропуск ветки: %v", err), label)
		st.addMissed(label, baseURL, 1, 1)
		return prevText, true
	}
	crumbs, _, totalPages, pErr := parseForumPageLabels(firstText)
	if pErr != nil {
		updateConsoleProgress(fmt.Sprintf("Ошибка меток: %v", pErr), label)
		st.addMissed(label, baseURL, 1, 1)
		return firstText, true
	}
	branchName := strings.Join(crumbs, " > ")

	lastText := firstText
	for page := 1; page <= totalPages; page++ {
		updateConsoleProgress(fmt.Sprintf("Стр. %d/%d...", page, totalPages), branchName)
		snapText := firstText
		if page > 1 {
			var loadErr error
			snapText, keepGoing, loadErr = waitLoadedForumPage(buildForumPageURL(baseURL, page), page, crumbs, lastText)
			if !keepGoing {
				return ReadWindowsClipboardText(), false
			}
			if loadErr != nil {
				updateConsoleProgress(fmt.Sprintf("Пропуск стр. %d/%d", page, totalPages), branchName)
				st.addMissed(branchName, baseURL, page, totalPages)
				continue
			}
		}
		lastText = snapText
		now := time.Now().Format("15:04:05")
		res, sErr := ProcessForumClipboard2In1(root, snapText)
		if sErr != nil {
			updateConsoleProgress(fmt.Sprintf("Пропуск стр. %d/%d", page, totalPages), branchName)
			st.addMissed(branchName, baseURL, page, totalPages)
			continue
		}
		printForum2In1Outcome(now, res, st)
	}
	return lastText, true
}

func retryMissedForumPages(root, prevText string, st *forumSessionStats) (string, bool) {
	if len(st.missed) == 0 {
		return prevText, true
	}
	pending := append([]missedForumPage(nil), st.missed...)
	last := prevText
	for idx, m := range pending {
		updateConsoleProgress(fmt.Sprintf("Добор пропущенной стр. %d (%d/%d)...", m.Page, idx+1, len(pending)), m.Branch)
		parts := strings.Split(m.Branch, " > ")
		snapText, keepGoing, loadErr := waitLoadedForumPage(buildForumPageURL(m.BaseURL, m.Page), m.Page, parts, last)
		if !keepGoing {
			return ReadWindowsClipboardText(), false
		}
		if loadErr != nil {
			continue
		}
		last = snapText
		res, sErr := ProcessForumClipboard2In1(root, snapText)
		if sErr != nil {
			continue
		}
		st.removeMissed(m.Branch, m.Page)
		printForum2In1Outcome(time.Now().Format("15:04:05"), res, st)
	}
	return last, true
}
