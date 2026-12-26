package appxml

import "fmt"

// runForumModuleQueue (W / Up): runs full auto-crawl across all selected categories in forum_auto_queue.json.
func runForumModuleQueue(root string, st *forumSessionStats) string {
	queue := LoadForumAutoQueue(root)
	if len(queue) == 0 {
		startConsoleRun("W / ↑ (Очередь категорий)", "Проверка очереди...")
		finishConsoleRun("Очередь выбранных категорий пуста")
		return ReadWindowsClipboardText()
	}

	startConsoleRun("W / ↑ (Очередь категорий)", fmt.Sprintf("Авто-обход выбранных категорий (%d шт.)...", len(queue)))
	runStats := &forumSessionStats{}
	last := ReadWindowsClipboardText()

	for i, item := range queue {
		updateConsoleProgress(fmt.Sprintf("Раздел %d/%d — обход страниц...", i+1, len(queue)), item.Branch)
		var ok bool
		last, ok = runSingleBranchByURL(root, item.URL, item.Branch, item.Parts, last, runStats)
		if !ok {
			st.added += runStats.added
			st.updated += runStats.updated
			st.games += runStats.games
			finishConsoleRun(fmt.Sprintf("Остановлено (Esc) на разделе %d/%d", i+1, len(queue)))
			return last
		}
	}

	last, _ = retryMissedForumPages(root, last, runStats)
	st.added += runStats.added
	st.updated += runStats.updated
	st.games += runStats.games
	finishConsoleRun(fmt.Sprintf("Пройдены все %d категорий очереди", len(queue)))
	return last
}
