package appxml

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

type consoleRunRecord struct {
	Time    string `json:"time"`
	Mode    string `json:"mode"`
	Pages   int    `json:"pages"`
	Added   int    `json:"added"`
	Updated int    `json:"updated"`
	Note    string `json:"note"`
}

type consoleDashboardState struct {
	mu              sync.Mutex
	root            string
	enabled         bool
	activeMode      string
	statusLine      string
	currentItem     string
	sessionBranches map[string]bool
	sessionPages    int
	sessionTopics   int
	sessionAdded    int
	sessionUpd      int
	totalDB         int
	recentRuns      []consoleRunRecord
}

var consoleDash consoleDashboardState

func initConsoleDashboard(root string) {
	consoleDash.mu.Lock()
	consoleDash.root = root
	consoleDash.enabled = true
	consoleDash.activeMode = "Ожидание команды"
	consoleDash.statusLine = "Готов к работе. Нажмите A/←, D/→, Ctrl+←/→, S/↓, Ctrl+↓ или Ctrl+W/↑"
	consoleDash.currentItem = "-"
	consoleDash.sessionBranches = make(map[string]bool)
	meta := LoadForumSessionMeta(root)
	consoleDash.recentRuns = append([]consoleRunRecord(nil), meta.RecentRuns...)
	db := GetForumDBStatus(root)
	consoleDash.totalDB = db.Count
	consoleDash.mu.Unlock()
	renderConsoleDashboard()
}

func startConsoleRun(mode, status string) {
	consoleDash.mu.Lock()
	consoleDash.activeMode = mode
	consoleDash.statusLine = status
	consoleDash.mu.Unlock()
	renderConsoleDashboard()
}

func updateConsoleProgress(status, currentItem string) {
	consoleDash.mu.Lock()
	if status != "" {
		consoleDash.statusLine = status
	}
	if currentItem != "" {
		consoleDash.currentItem = currentItem
	}
	consoleDash.mu.Unlock()
	renderConsoleDashboard()
}

func recordConsolePageOutcome(branch string, pageNum, totalPages, added, updated, totalDB int) {
	consoleDash.mu.Lock()
	if consoleDash.sessionBranches == nil {
		consoleDash.sessionBranches = make(map[string]bool)
	}
	if branch != "" {
		consoleDash.sessionBranches[branch] = true
	}
	consoleDash.sessionPages++
	consoleDash.sessionTopics += added + updated
	consoleDash.sessionAdded += added
	consoleDash.sessionUpd += updated
	if totalDB > 0 {
		consoleDash.totalDB = totalDB
	}
	pageStatus := fmt.Sprintf("Стр. %d/%d", pageNum, totalPages)
	if consoleDash.root != "" && branch != "" {
		if missInfo := formatBranchDiskProgress(consoleDash.root, branch, totalPages); missInfo != "" {
			pageStatus = fmt.Sprintf("Стр. %d/%d (%s)", pageNum, totalPages, missInfo)
		}
	}
	consoleDash.currentItem = fmt.Sprintf("%s | %s", branch, pageStatus)
	consoleDash.statusLine = fmt.Sprintf("Получено: +%d нов. / ~%d обн.", added, updated)

	rec := consoleRunRecord{
		Time:    time.Now().Format("15:04:05"),
		Mode:    branch,
		Pages:   pageNum,
		Added:   added,
		Updated: updated,
		Note:    pageStatus,
	}
	consoleDash.recentRuns = append([]consoleRunRecord{rec}, consoleDash.recentRuns...)
	if len(consoleDash.recentRuns) > 3 {
		consoleDash.recentRuns = consoleDash.recentRuns[:3]
	}
	root := consoleDash.root
	runsCopy := append([]consoleRunRecord(nil), consoleDash.recentRuns...)
	consoleDash.mu.Unlock()

	if root != "" {
		SaveForumRecentRuns(root, runsCopy)
	}
	renderConsoleDashboard()
}

func finishConsoleRun(note string) {
	consoleDash.mu.Lock()
	consoleDash.activeMode = "Ожидание команды"
	if note != "" {
		consoleDash.statusLine = note
	}
	consoleDash.mu.Unlock()
	renderConsoleDashboard()
}

func formatBranchDiskProgress(rootDir, branchRel string, totalPages int) string {
	parts := strings.Split(branchRel, " > ")
	safeParts := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			safeParts = append(safeParts, sanitizeSliceName(t))
		}
	}
	if len(safeParts) == 0 || totalPages <= 0 {
		return ""
	}
	branchDir := strings.Join(append([]string{rootDir, "local_data", "textdata"}, safeParts...), string([]byte{'\\'}))
	savedCnt, missCnt, missRanges := FormatMissingPageRanges(branchDir, totalPages)
	if missCnt == 0 {
		return fmt.Sprintf("сохр: %d/%d, полная", savedCnt, totalPages)
	}
	return fmt.Sprintf("сохр: %d/%d, нет: %s", savedCnt, totalPages, missRanges)
}

func renderConsoleDashboard() {
	consoleDash.mu.Lock()
	if !consoleDash.enabled {
		consoleDash.mu.Unlock()
		return
	}
	root := consoleDash.root
	mode := consoleDash.activeMode
	status := consoleDash.statusLine
	curItem := consoleDash.currentItem
	sBranches := len(consoleDash.sessionBranches)
	sPages := consoleDash.sessionPages
	sAdded := consoleDash.sessionAdded
	sUpd := consoleDash.sessionUpd
	totalDB := consoleDash.totalDB
	runs := append([]consoleRunRecord(nil), consoleDash.recentRuns...)
	consoleDash.mu.Unlock()

	grab := GetForumGrabStatus(root)
	qLen := len(LoadForumAutoQueue(root))
	if totalDB == 0 {
		totalDB = GetForumDBStatus(root).Count
	}

	var b strings.Builder
	b.WriteString("\033[H\033[2J")
	b.WriteString(ansiCyan + ansiBold + "1. ИНСТРУКЦИЯ" + ansiReset + "\n")
	fmt.Fprintf(&b, "  %s[A / ←]%s      Текущая + предыдущая стр. %s(выход из view-source)%s\n", ansiCyan+ansiBold, ansiReset, ansiGray, ansiReset)
	fmt.Fprintf(&b, "  %s[D / →]%s      Текущая + следующая стр.  %s(выход из view-source)%s\n", ansiCyan+ansiBold, ansiReset, ansiGray, ansiReset)
	fmt.Fprintf(&b, "  %s[Ctrl + ←/→]%s Пройти весь текущий форум до конца %s(влево/вправо)%s\n", ansiGreen+ansiBold, ansiReset, ansiGray, ansiReset)
	fmt.Fprintf(&b, "  %s[S / ↓]%s      Обновить первые страницы выбранных категорий\n", ansiYellow+ansiBold, ansiReset)
	fmt.Fprintf(&b, "  %s[Ctrl + ↓]%s   Обновить первые 3 страницы выбранных категорий\n", ansiYellow+ansiBold, ansiReset)
	fmt.Fprintf(&b, "  %s[Ctrl + W/↑]%s Выполнить очередь выбранных категорий %s(авто-обход)%s\n", ansiGreen+ansiBold, ansiReset, ansiGray, ansiReset)
	fmt.Fprintf(&b, "  %s[Esc]%s        Остановить текущий модуль %s(не закрывая окно)%s\n\n", ansiRed+ansiBold, ansiReset, ansiGray, ansiReset)

	b.WriteString(ansiCyan + ansiBold + "2. ОБЩАЯ ИНФОРМАЦИЯ" + ansiReset + "\n")
	fmt.Fprintf(&b, "  Веток: %s%d%s | Страниц: %s%d%s | Карточек в БД: %s%d%s | В очереди: %s%d%s\n\n",
		ansiCyan+ansiBold, grab.BranchesCount, ansiReset,
		ansiYellow+ansiBold, grab.PagesCount, ansiReset,
		ansiGreen+ansiBold, totalDB, ansiReset,
		ansiYellow+ansiBold, qLen, ansiReset)

	b.WriteString(ansiCyan + ansiBold + "3. ТЕКУЩАЯ СЕССИЯ" + ansiReset + "\n")
	fmt.Fprintf(&b, "  Режим:   %s%s%s\n", ansiYellow+ansiBold, padCleanLine(mode, 72), ansiReset)
	fmt.Fprintf(&b, "  Текущая: %s%s%s\n", ansiCyan, padCleanLine(curItem, 72), ansiReset)
	fmt.Fprintf(&b, "  Статус:  %s%s%s\n", ansiGreen, padCleanLine(status, 72), ansiReset)
	fmt.Fprintf(&b, "  %sОбщее за сессию:%s Веток: %s%d%s | Страниц: %s%d%s | Новых: %s+%d%s | Обновлено: %s~%d%s\n\n",
		ansiBold, ansiReset,
		ansiCyan+ansiBold, sBranches, ansiReset,
		ansiYellow+ansiBold, sPages, ansiReset,
		ansiGreen+ansiBold, sAdded, ansiReset,
		ansiYellow+ansiBold, sUpd, ansiReset)

	b.WriteString(ansiCyan + ansiBold + "4. ТРИ ПОСЛЕДНИХ ПРОГОНА" + ansiReset + "\n")
	for i := 0; i < 3; i++ {
		if i < len(runs) {
			r := runs[i]
			pageStat := r.Note
			if pageStat == "" && r.Pages > 0 {
				pageStat = fmt.Sprintf("стр. %d", r.Pages)
			}
			fmt.Fprintf(&b, "  %s%d)%s %s[%s]%s %s%s%s | %s%s%s | %s+%d нов.%s / %s~%d обн.%s\n",
				ansiCyan+ansiBold, i+1, ansiReset,
				ansiGray, r.Time, ansiReset,
				ansiCyan, padCleanLine(r.Mode, 44), ansiReset,
				ansiYellow, padCleanLine(pageStat, 34), ansiReset,
				ansiGreen+ansiBold, r.Added, ansiReset,
				ansiYellow+ansiBold, r.Updated, ansiReset)
		} else {
			fmt.Fprintf(&b, "  %s%d)%s %s—%s\n", ansiGray, i+1, ansiReset, ansiGray, ansiReset)
		}
	}
	b.WriteString("\n")
	fmt.Print(b.String())
}

func padCleanLine(s string, maxLen int) string {
	clean := strings.ReplaceAll(strings.ReplaceAll(s, "\r", " "), "\n", " ")
	runes := []rune(clean)
	if len(runes) > maxLen {
		return string(runes[:maxLen-1]) + "…"
	}
	return clean
}
