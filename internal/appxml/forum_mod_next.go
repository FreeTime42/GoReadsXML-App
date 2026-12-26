package appxml

import (
	"fmt"
	"strings"
	"time"
)

// runForumModuleNext (D / Right): checks session visit log (f=ID&start=OFFSET), enters view-source only for unvisited pages, and advances to next page.
func runForumModuleNext(root string, st *forumSessionStats) string {
	startConsoleRun("D / → (Текущая + следующая)", "Оценка состояния вкладки (F6)...")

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

	expectedCurPage := (pageSt.StartOffset / 50) + 1
	var crumbs []string
	var curPage int
	totalPages := 0
	lastText := ""
	curAlreadyVisited := false

	if entry, hit := getRememberedCapturedPage(pageSt); hit {
		curAlreadyVisited = true
		crumbs = entry.Crumbs
		curPage = entry.CurPage
		totalPages = entry.TotalPages
		updateConsoleProgress(fmt.Sprintf("Стр. %d уже в логе сессии — переход далее...", curPage), pageSt.CleanURL)
	} else {
		visualLabel := pageSt.CleanURL
		visualStatus := fmt.Sprintf("Захват текущей стр. %d (%s)...", expectedCurPage, pageSt.ModeLabel())
		if vCrumbs, vCur, vTot, vOK := resolveCurrentSectionPageMeta(pageSt); vOK {
			expectedCurPage = vCur
			if len(vCrumbs) > 0 {
				visualLabel = strings.Join(vCrumbs, " > ")
			}
			visualStatus = fmt.Sprintf("Захват текущей стр. %d/%d...", vCur, vTot)
		}
		updateConsoleProgress(visualStatus, visualLabel)
		var curText string
		if pageSt.IsViewSource {
			txt, grabOk := grabBrowserPageText()
			if !grabOk {
				finishConsoleRun("Остановлено пользователем")
				return ReadWindowsClipboardText()
			}
			curText = txt
		} else {
			snapText, keepGoing, loadErr := waitLoadedForumPage(pageSt.CleanURL, expectedCurPage, nil, "")
			if !keepGoing {
				_ = exitViewSourceToNormalURL(pageSt.CleanURL)
				finishConsoleRun("Остановлено (Esc)")
				return ReadWindowsClipboardText()
			}
			if loadErr != nil {
				_ = exitViewSourceToNormalURL(pageSt.CleanURL)
				finishConsoleRun(fmt.Sprintf("Ошибка загрузки стр. %d", expectedCurPage))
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

	finalPage := curPage
	note := fmt.Sprintf("Готово (стр. %d/%d, следующей нет)", curPage, totalPages)
	if totalPages == 0 || curPage < totalPages {
		nextPage := curPage + 1
		nextURL := buildForumPageURL(pageSt.CleanURL, nextPage)
		nextSt := parseBrowserAddress(nextURL)

		if _, nextHit := getRememberedCapturedPage(nextSt); nextHit {
			finalPage = nextPage
			if curAlreadyVisited {
				note = fmt.Sprintf("Перелистнуто на стр. %d (обе уже в логе сессии)", nextPage)
			} else {
				note = fmt.Sprintf("Стр. %d взята, стр. %d уже в логе сессии", curPage, nextPage)
			}
		} else {
			updateConsoleProgress(fmt.Sprintf("Переход на следующую стр. %d...", nextPage), strings.Join(crumbs, " > "))
			snapText, keepGoing, loadErr := waitLoadedForumPage(nextURL, nextPage, crumbs, lastText)
			if !keepGoing {
				_ = exitViewSourceToNormalURL(nextURL)
				finishConsoleRun("Остановлено (Esc)")
				return ReadWindowsClipboardText()
			}
			if loadErr != nil {
				note = fmt.Sprintf("Стр. %d пропущена: %v", nextPage, loadErr)
			} else {
				lastText = snapText
				finalPage = nextPage
				if nCrumbs, nCur, nTot, pErr := parseForumPageLabels(snapText); pErr == nil {
					rememberCapturedPage(nextURL, nCrumbs, nCur, nTot)
				} else {
					rememberCapturedPage(nextURL, crumbs, nextPage, totalPages)
				}
				if res, sErr := ProcessForumClipboard2In1(root, snapText); sErr == nil {
					printForum2In1Outcome(time.Now().Format("15:04:05"), res, st)
				}
				if curAlreadyVisited {
					note = fmt.Sprintf("Готово (стр. %d в логе, взята стр. %d)", curPage, nextPage)
				} else {
					note = fmt.Sprintf("Готово (стр. %d и %d)", curPage, nextPage)
				}
			}
		}
	}

	normalTarget := buildForumPageURL(pageSt.CleanURL, finalPage)
	if pageSt.IsViewSource || finalPage != curPage {
		if exitViewSourceToNormalURL(normalTarget) {
			_ = sleepWithEsc(500 * time.Millisecond)
		}
	}
	finishConsoleRun(note)
	return lastText
}
