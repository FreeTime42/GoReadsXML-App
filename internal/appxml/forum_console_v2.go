package appxml

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// RunForumGrabV2Console loops continuously: waits for double-F1, inspects real pages and labels, pauses on Esc.
func RunForumGrabV2Console() {
	EnableConsoleColors()
	fmt.Printf("%s===============================================================%s\n", ansiCyan, ansiReset)
	fmt.Printf("%s  GoReadsXML Grabber v2 — Чтение меток и обход ветки%s\n", ansiBold+ansiCyan, ansiReset)
	fmt.Printf("%s  1. Откройте ветку в браузере и дважды нажмите F1 (за 2 сек).%s\n", ansiYellow, ansiReset)
	fmt.Printf("%s  2. Esc — пауза (окно не закрывается). Крестик (X) — выход.%s\n", ansiGray, ansiReset)
	fmt.Printf("%s===============================================================%s\n\n", ansiCyan, ansiReset)

	for {
		fmt.Printf("%s[%s] [ОЖИДАНИЕ]%s Нажмите F1 дважды в течение 2 сек. для старта...\n", ansiGray, time.Now().Format("15:04:05"), ansiReset)
		if !waitDoubleF1OrEsc() {
			waitEscRelease()
			fmt.Printf("%s[%s] [ПАУЗА]%s Нажата клавиша Esc. Ждём нового двойного F1.\n\n", ansiYellow, time.Now().Format("15:04:05"), ansiReset)
			continue
		}
		if !sleepWithEsc(250 * time.Millisecond) {
			waitEscRelease()
			fmt.Printf("%s[%s] [ПАУЗА]%s Остановлено по Esc.\n\n", ansiYellow, time.Now().Format("15:04:05"), ansiReset)
			continue
		}
		runV2InspectBranch(2500 * time.Millisecond)
		waitEscRelease()
	}
}

func runV2InspectBranch(pageDelay time.Duration) {
	rawURL, ok := grabBrowserURL()
	if !ok {
		return
	}
	pageText, ok := grabBrowserPageText()
	if !ok {
		return
	}
	crumbs, curPage, totalPages, err := parseForumPageLabels(pageText)
	if err != nil {
		fmt.Printf("%s[%s] [ОШИБКА МЕТОК]%s %v\n\n", ansiRed+ansiBold, time.Now().Format("15:04:05"), ansiReset, err)
		return
	}
	branchPath := strings.Join(crumbs, " > ")
	fmt.Printf("%s[%s] [ВЕТКА]%s %s%s%s | Сейчас открыта: %sСтр. %d/%d%s\n",
		ansiGreen+ansiBold, time.Now().Format("15:04:05"), ansiReset, ansiBold, branchPath, ansiReset, ansiCyan, curPage, totalPages, ansiReset)
	fmt.Printf("           %s[БАЗОВЫЙ URL]%s %s\n\n", ansiGray, ansiReset, rawURL)

	for page := 1; page <= totalPages; page++ {
		targetURL := buildForumPageURL(rawURL, page)
		if !navigateBrowserToURL(targetURL) || !sleepWithEsc(pageDelay) {
			fmt.Printf("\n%s[%s] [ПАУЗА]%s Остановлено пользователем (Esc) на стр. %d/%d.\n\n",
				ansiYellow+ansiBold, time.Now().Format("15:04:05"), ansiReset, page, totalPages)
			return
		}
		snapText, ok := grabBrowserPageText()
		if !ok {
			fmt.Printf("\n%s[%s] [ПАУЗА]%s Остановлено по Esc.\n\n", ansiYellow+ansiBold, time.Now().Format("15:04:05"), ansiReset)
			return
		}
		pCrumbs, pCur, pTotal, pErr := parseForumPageLabels(snapText)
		if pErr != nil {
			fmt.Printf("%s[%s] [ПЕРЕХОД %d/%d]%s Сайт вернул нераспознанный текст: %v\n",
				ansiRed, time.Now().Format("15:04:05"), page, totalPages, ansiReset, pErr)
			continue
		}
		fmt.Printf("%s[%s] [ПЕРЕХОД %d/%d]%s Сайт показывает: %sСтр. %d/%d%s | %s\n",
			ansiCyan+ansiBold, time.Now().Format("15:04:05"), page, totalPages, ansiReset,
			ansiGreen+ansiBold, pCur, pTotal, ansiReset, strings.Join(pCrumbs, " > "))
	}
	fmt.Printf("\n%s[%s] [ЗАВЕРШЕНО]%s Просмотрены все %d страниц ветки.\n\n", ansiGreen+ansiBold, time.Now().Format("15:04:05"), ansiReset, totalPages)
}

func grabBrowserURL() (string, bool) {
	pressKey(vkF6)
	if !sleepWithEsc(150 * time.Millisecond) {
		return "", false
	}
	pressCombo(vkControl, vkKeyC)
	if !sleepWithEsc(150 * time.Millisecond) {
		return "", false
	}
	pressKey(vkF6)
	_ = sleepWithEsc(100 * time.Millisecond)
	rawURL := strings.TrimSpace(ReadWindowsClipboardText())
	rawURL = strings.TrimPrefix(rawURL, "view-source:")
	if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		fmt.Printf("%s[%s] [ОШИБКА URL]%s Не удалось прочитать ссылку из адресной строки.\n\n",
			ansiRed+ansiBold, time.Now().Format("15:04:05"), ansiReset)
		return "", false
	}
	return rawURL, true
}

func grabBrowserPageText() (string, bool) {
	waitNavKeysRelease()
	pressCombo(vkControl, vkKeyA)
	if !sleepWithEsc(120 * time.Millisecond) {
		return "", false
	}
	pressCombo(vkControl, vkKeyC)
	if !sleepWithEsc(150 * time.Millisecond) {
		return "", false
	}
	return ReadWindowsClipboardText(), true
}

func navigateBrowserToURL(targetURL string) bool {
	waitNavKeysRelease()
	navURL := strings.TrimSpace(targetURL)
	if (strings.HasPrefix(navURL, "http://") || strings.HasPrefix(navURL, "https://")) && !strings.HasPrefix(navURL, "view-source:") {
		navURL = "view-source:" + navURL
	}
	if err := SetWindowsClipboardText(navURL); err != nil {
		return false
	}
	pressKey(vkF6)
	if !sleepWithEsc(140 * time.Millisecond) {
		return false
	}
	pressCombo(vkControl, vkKeyA)
	if !sleepWithEsc(60 * time.Millisecond) {
		return false
	}
	pressCombo(vkControl, vkKeyV)
	if !sleepWithEsc(140 * time.Millisecond) {
		return false
	}
	pressKey(vkReturn)
	return true
}

func parseForumPageLabels(raw string) ([]string, int, int, error) {
	clean := strings.ReplaceAll(raw, "\r\n", "\n")
	lines := strings.Split(clean, "\n")
	if err := validateForumPage(clean); err != nil {
		return nil, 0, 0, err
	}
	crumbs := extractBreadcrumbs(lines)
	if len(crumbs) == 0 {
		return nil, 0, 0, fmt.Errorf("не найдены хлебные крошки ветки")
	}
	curPage, totalPages := detectPageNumbers(clean)
	if curPage <= 0 || totalPages <= 0 {
		return nil, 0, 0, fmt.Errorf("не найден номер страницы")
	}
	return crumbs, curPage, totalPages, nil
}

// LaunchForumGrabV2Binary opens a separate cmd console window running bin/forumgrab2.exe.
func LaunchForumGrabV2Binary(ctx context.Context, rootDir string) error {
	absRoot, err := filepath.Abs(rootDir)
	if err != nil {
		absRoot = rootDir
	}
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	binPath := filepath.Join(absRoot, "bin", "forumgrab2"+ext)
	if _, stErr := os.Stat(binPath); stErr != nil {
		return fmt.Errorf("консольный бинарник %s не найден", binPath)
	}
	bgCtx := context.WithoutCancel(ctx)
	if runtime.GOOS == "windows" {
		cmd := exec.CommandContext(bgCtx, "cmd.exe")
		cmd.Dir = absRoot
		cmd.SysProcAttr = &syscall.SysProcAttr{
			CmdLine: `cmd.exe /c start "GoReadsXML Grabber v2" "` + binPath + `"`,
		}
		return cmd.Start()
	}
	cmd := exec.CommandContext(bgCtx, binPath) // #nosec G204
	cmd.Dir = absRoot
	return cmd.Start()
}

// IsForumGrabV2Running checks whether any forumgrab2.exe process is currently active on Windows.
func IsForumGrabV2Running() bool {
	if runtime.GOOS != "windows" {
		return false
	}
	snap, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return false
	}
	defer func() { _ = syscall.CloseHandle(snap) }()

	var entry syscall.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	if err := syscall.Process32First(snap, &entry); err != nil {
		return false
	}
	for {
		name := strings.ToLower(syscall.UTF16ToString(entry.ExeFile[:]))
		if name == "forumgrab2.exe" {
			return true
		}
		if err := syscall.Process32Next(snap, &entry); err != nil {
			break
		}
	}
	return false
}
