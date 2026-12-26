package appxml

import (
	"fmt"
	"time"
)

// runForumModuleFirstPages (S / Down -> maxPages=1, Ctrl+Down -> maxPages=3): updates the first N pages for every selected category in forum_auto_queue.json.
func runForumModuleFirstPages(root string, maxPages int, st *forumSessionStats) string {
	if maxPages < 1 {
		maxPages = 1
	}
	modeTitle := "S / ↓ (Первые страницы)"
	if maxPages > 1 {
		modeTitle = fmt.Sprintf("Ctrl + ↓ (Первые %d стр. категорий)", maxPages)
	}

	queue := LoadForumAutoQueue(root)
	if len(queue) == 0 {
		startConsoleRun(modeTitle, "Проверка очереди...")
		finishConsoleRun("Очередь выбранных категорий пуста")
		return ReadWindowsClipboardText()
	}

	startConsoleRun(modeTitle, fmt.Sprintf("Обновление первых %d стр. (%d кат.)...", maxPages, len(queue)))
	runStats := &forumSessionStats{}
	lastText := ReadWindowsClipboardText()

	for i, item := range queue {
		totalInBranch := 0
		for p := 1; p <= maxPages; p++ {
			if totalInBranch > 0 && p > totalInBranch {
				break
			}
			updateConsoleProgress(fmt.Sprintf("Категория %d/%d — стр. %d/%d...", i+1, len(queue), p, maxPages), item.Branch)
			snapText, keepGoing, loadErr := waitLoadedForumPage(buildForumPageURL(item.URL, p), p, item.Parts, lastText)
			if !keepGoing {
				st.added += runStats.added
				st.updated += runStats.updated
				st.games += runStats.games
				finishConsoleRun(fmt.Sprintf("Остановлено (Esc) на %d/%d (стр. %d)", i+1, len(queue), p))
				return ReadWindowsClipboardText()
			}
			now := time.Now().Format("15:04:05")
			if loadErr != nil {
				runStats.addMissed(item.Branch, item.URL, p, maxPages)
				continue
			}
			lastText = snapText
			if _, _, tot, pErr := parseForumPageLabels(snapText); pErr == nil && tot > 0 {
				totalInBranch = tot
			}
			res, sErr := ProcessForumClipboard2In1(root, snapText)
			if sErr != nil {
				runStats.addMissed(item.Branch, item.URL, p, maxPages)
				continue
			}
			printForum2In1Outcome(now, res, runStats)
		}
	}

	lastText, _ = retryMissedForumPages(root, lastText, runStats)
	st.added += runStats.added
	st.updated += runStats.updated
	st.games += runStats.games
	if maxPages > 1 {
		finishConsoleRun(fmt.Sprintf("Обновлены первые %d стр. (%d кат.)", maxPages, len(queue)))
	} else {
		finishConsoleRun(fmt.Sprintf("Обновлены первые страницы (%d кат.)", len(queue)))
	}
	return lastText
}
