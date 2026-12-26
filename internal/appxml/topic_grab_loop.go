package appxml

import (
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"
)

func countTopicErrorFiles(rootDir string) int {
	entries, err := os.ReadDir(filepath.Join(forumDiffRawDir(rootDir), "errors"))
	if err != nil {
		return 0
	}
	n := 0
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".txt") {
			n++
		}
	}
	return n
}

func matchTopicAltHotkey(caps bool) (group string, limit int, label string) {
	if !isKeyDown(vkMenu) || isKeyDown(vkControl) {
		return "", 0, ""
	}
	m := 1
	if caps {
		m = 2
	}
	specs := []struct {
		vk, base int
		grp      string
		name     string
	}{
		{0x31, 5, "orange", "Оранжевые"}, {0x32, 50, "orange", "Оранжевые"}, {0x33, 500, "orange", "Оранжевые"},
		{0x34, 5, "blue", "Синие (old)"}, {0x35, 50, "blue", "Синие (old)"}, {0x36, 500, "blue", "Синие (old)"},
		{0x37, 5, "all", "Всё"}, {0x38, 50, "all", "Всё"}, {0x39, 500, "all", "Всё"},
		{0x30, -1, "all", "Всё (полный прогон)"},
	}
	for _, s := range specs {
		if isKeyDown(s.vk) {
			if s.base < 0 {
				return s.grp, -1, "Alt+0 — " + s.name
			}
			lim := s.base * m
			return s.grp, lim, fmt.Sprintf("%s: %d шт.", s.name, lim)
		}
	}
	return "", 0, ""
}

func renderTopicRawDashboard(orCnt, blCnt, grCnt, savedCnt, errFiles int, caps bool, mode, status string, runs []string) {
	fmt.Print("\033[H\033[2J")
	cTxt, nums := "\033[90mВЫКЛ (5 / 50 / 500)\033[0m", "5 / 50 / 500"
	if caps {
		cTxt, nums = "\033[1;32mВКЛ (10 / 100 / 1000)\033[0m", "10 / 100 / 1000"
	}
	fmt.Printf("\033[1;36m1. КОМАНДЫ\033[0m  |  CapsLock: %s\n", cTxt)
	fmt.Printf("  \033[33m[Alt + 1 / 2 / 3]\033[0m Оранжевые (новые): %s   \033[34m[Alt + 4 / 5 / 6]\033[0m Синие (old): %s\n", nums, nums)
	fmt.Printf("  \033[32m[Alt + 7 / 8 / 9]\033[0m Всё (ор+син+база): %s   \033[36m[Alt + 0]\033[0m Всё без лимита | \033[31m[Esc]\033[0m Стоп | \033[90m[Ctrl+C]\033[0m Выход\n\n", nums)
	fmt.Printf("\033[1;36m2. ОЧЕРЕДЬ:\033[0m \033[33m🟠 %d\033[0m | \033[34m🔵 %d\033[0m | \033[32m🟢 %d (база)\033[0m | \033[1;32m✔ Готово: %d\033[0m | \033[31m⚠ Ошибок: %d\033[0m\n\n", orCnt, blCnt, grCnt, savedCnt, errFiles)
	fmt.Printf("\033[1;36m3. СЕССИЯ:\033[0m %s — %s\n\n\033[1;36m4. ТРИ ПОСЛЕДНИХ ПРОГОНА\033[0m\n", mode, status)
	for i := 0; i < 3; i++ {
		line := "-"
		if i < len(runs) && strings.TrimSpace(runs[i]) != "" {
			line = runs[i]
		}
		fmt.Printf("  %d) %s\n", i+1, line)
	}
}

// RunTopicRawConsole starts the keyboard-driven topic collector console.
func RunTopicRawConsole() {
	EnableConsoleColors()
	root := resolveProjectRoot()
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt)
	orQ, blQ, grQ, svCnt := collectDiffRawQueues(root)
	lastCaps := isCapsLockOn()
	var runs []string
	renderTopicRawDashboard(len(orQ), len(blQ), len(grQ), svCnt, countTopicErrorFiles(root), lastCaps, "Ожидание", "\033[32mОткройте браузер и нажмите Alt+1..9 или Alt+0.\033[0m", runs)
	ticker := time.NewTicker(60 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-sigCh:
			_, _, _, _ = finalizeTopicCardsStream(root)
			return
		case <-ticker.C:
			caps := isCapsLockOn()
			if caps != lastCaps {
				lastCaps = caps
				renderTopicRawDashboard(len(orQ), len(blQ), len(grQ), svCnt, countTopicErrorFiles(root), caps, "Ожидание", "\033[33mМножитель CapsLock обновлён.\033[0m", runs)
			}
			grp, limit, label := matchTopicAltHotkey(caps)
			if limit == 0 {
				continue
			}
			time.Sleep(300 * time.Millisecond)
			orQ, blQ, grQ, svCnt = collectDiffRawQueues(root)
			queue, kind := orQ, "Оранжевая"
			switch grp {
			case "blue":
				queue, kind = blQ, "Синяя (old)"
			case "all":
				queue, kind = append(append(append([]string(nil), orQ...), blQ...), grQ...), "Всё (ор+син+база)"
			}
			renderTopicRawDashboard(len(orQ), len(blQ), len(grQ), svCnt, countTopicErrorFiles(root), caps, label, "\033[36mИдёт сбор карточек...\033[0m", runs)
			okCnt, errCnt, stopped := grabRawTopicBatch(root, queue, limit, kind)
			tot, cl, sk, b := finalizeTopicCardsStream(root)
			orQ, blQ, grQ, svCnt = collectDiffRawQueues(root)
			resNote := fmt.Sprintf("[%s] %s: ✔%d, ⚠%d | пачек:%d (база:%d, закр:%d, проп:%d)", time.Now().Format("15:04:05"), label, okCnt, errCnt, b, tot, cl, sk)
			if stopped {
				resNote += " [Стоп]"
			}
			runs = append([]string{resNote}, runs...)
			if len(runs) > 3 {
				runs = runs[:3]
			}
			renderTopicRawDashboard(len(orQ), len(blQ), len(grQ), svCnt, countTopicErrorFiles(root), caps, "Ожидание", "\033[32m"+resNote+"\033[0m", runs)
			time.Sleep(350 * time.Millisecond)
		}
	}
}
