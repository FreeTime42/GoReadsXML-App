package appxml

import (
	"fmt"
	"strings"
	"time"
)

// runForumModuleSweep (Ctrl+Left / Ctrl+Right): sweeps all remaining pages of the current forum section in the chosen direction.
func runForumModuleSweep(root string, dir int, st *forumSessionStats) string {
	modeTitle := "Ctrl + → (Весь форум вправо до конца)"
	if dir < 0 {
		modeTitle = "Ctrl + ← (Весь форум влево до стр. 1)"
	}
	startConsoleRun(modeTitle, "Оценка состояния вкладки (F6)...")

	pageSt, ok := inspectBrowserState()
	if !ok {
		finishConsoleRun("Не удалось прочитать адресную строку")
		return ReadWindowsClipboardText()
	}
	if pageSt.Kind == pageKindForumTopic {
		finishConsoleRun(fmt.Sprintf("Пропуск: открыта тема (t=%s), не раздел", pageSt.TopicID))
		return ReadWindowsClipboardText()
	}
	if pageSt.Kind != pageKindForumSection {
		finishConsoleRun("Пропуск: страница не является разделом форума")
		return ReadWindowsClipboardText()
	}

	crumbs, curPage, totalPages, resolved := resolveCurrentSectionPageMeta(pageSt)
	lastText := ""
	if !resolved || totalPages <= 0 {
		updateConsoleProgress(fmt.Sprintf("Определение границ форума (стр. %d)...", curPage), pageSt.CleanURL)
		var curText string
		if pageSt.IsViewSource {
			txt, grabOk := grabBrowserPageText()
			if !grabOk {
				finishConsoleRun("Остановлено пользователем")
				return ReadWindowsClipboardText()
			}
			curText = txt
		} else {
			snapText, keepGoing, loadErr := waitLoadedForumPage(pageSt.CleanURL, curPage, nil, "")
			if !keepGoing {
				_ = exitViewSourceToNormalURL(pageSt.CleanURL)
				finishConsoleRun("Остановлено (Esc)")
				return ReadWindowsClipboardText()
			}
			if loadErr != nil {
				_ = exitViewSourceToNormalURL(pageSt.CleanURL)
				finishConsoleRun(fmt.Sprintf("Ошибка загрузки стр. %d", curPage))
				return ReadWindowsClipboardText()
			}
			curText = snapText
		}
		var err error
		crumbs, curPage, totalPages, err = parseForumPageLabels(curText)
		if err != nil {
			_ = exitViewSourceToNormalURL(pageSt.CleanURL)
			finishConsoleRun("Страница не распознана как раздел")
			return curText
		}
		if res, sErr := ProcessForumClipboard2In1(root, curText); sErr == nil {
			printForum2In1Outcome(time.Now().Format("15:04:05"), res, st)
			rememberCapturedPage(buildForumPageURL(pageSt.CleanURL, curPage), crumbs, curPage, totalPages)
		}
		lastText = curText
	}

	branchLabel := pageSt.CleanURL
	if len(crumbs) > 0 {
		branchLabel = strings.Join(crumbs, " > ")
	}
	endPage := totalPages
	if dir < 0 {
		endPage = 1
	}

	finalPage := curPage
	for p := curPage; ; p += dir {
		if dir > 0 && p > endPage {
			break
		}
		if dir < 0 && p < endPage {
			break
		}
		targetURL := buildForumPageURL(pageSt.CleanURL, p)
		targetSt := parseBrowserAddress(targetURL)
		if _, visited := getRememberedCapturedPage(targetSt); visited {
			finalPage = p
			updateConsoleProgress(fmt.Sprintf("Стр. %d/%d уже в логе сессии — пропуск...", p, totalPages), branchLabel)
			continue
		}

		updateConsoleProgress(fmt.Sprintf("Загрузка стр. %d/%d (до стр. %d)...", p, totalPages, endPage), branchLabel)
		snapText, keepGoing, loadErr := waitLoadedForumPage(targetURL, p, crumbs, lastText)
		if !keepGoing {
			_ = exitViewSourceToNormalURL(targetURL)
			finishConsoleRun(fmt.Sprintf("Остановлено (Esc) на стр. %d/%d", p, totalPages))
			return ReadWindowsClipboardText()
		}
		if loadErr != nil {
			st.addMissed(branchLabel, pageSt.CleanURL, p, totalPages)
			continue
		}
		lastText = snapText
		finalPage = p
		if nCrumbs, nCur, nTot, pErr := parseForumPageLabels(snapText); pErr == nil {
			rememberCapturedPage(targetURL, nCrumbs, nCur, nTot)
		} else {
			rememberCapturedPage(targetURL, crumbs, p, totalPages)
		}
		if res, sErr := ProcessForumClipboard2In1(root, snapText); sErr == nil {
			printForum2In1Outcome(time.Now().Format("15:04:05"), res, st)
		}
	}

	normalTarget := buildForumPageURL(pageSt.CleanURL, finalPage)
	if exitViewSourceToNormalURL(normalTarget) {
		_ = sleepWithEsc(500 * time.Millisecond)
	}
	finishConsoleRun(fmt.Sprintf("Форум пройден до стр. %d/%d", finalPage, totalPages))
	return lastText
}
