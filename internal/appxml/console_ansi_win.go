package appxml

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"syscall"
)

const (
	ansiReset  = "\033[0m"
	ansiBold   = "\033[1m"
	ansiCyan   = "\033[36m"
	ansiGreen  = "\033[32m"
	ansiYellow = "\033[33m"
	ansiRed    = "\033[31m"
	ansiGray   = "\033[90m"
)

// EnableConsoleColors enables virtual terminal ANSI colors on Windows stdout.
func EnableConsoleColors() {
	if runtime.GOOS != "windows" {
		return
	}
	h, err := syscall.GetStdHandle(syscall.STD_OUTPUT_HANDLE)
	if err != nil {
		return
	}
	var mode uint32
	if syscall.GetConsoleMode(h, &mode) == nil {
		procSetConsoleMode := modKernel32.NewProc("SetConsoleMode")
		_, _, _ = procSetConsoleMode.Call(uintptr(h), uintptr(mode|0x0004))
	}
}

// PrintInitialTextDataSummary prints current branches and saved page counts from local_data/textdata.
func PrintInitialTextDataSummary(rootDir string) {
	baseDir := filepath.Join(rootDir, "local_data", "textdata")
	branchPages := make(map[string]int)
	_ = filepath.WalkDir(baseDir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(strings.ToLower(d.Name()), ".txt") {
			return nil
		}
		rel, rErr := filepath.Rel(baseDir, filepath.Dir(p))
		if rErr != nil {
			return nil
		}
		branch := strings.ReplaceAll(rel, string(filepath.Separator), " > ")
		branchPages[branch]++
		return nil
	})
	if len(branchPages) == 0 {
		fmt.Printf("%s[СТАТУС] Папка local_data/textdata пока пуста — начните копировать страницы.%s\n\n", ansiYellow, ansiReset)
		return
	}
	var names []string
	totalPages := 0
	for k, v := range branchPages {
		names = append(names, k)
		totalPages += v
	}
	sort.Strings(names)
	fmt.Printf("%s[СВОДКА БАЗЫ] Веток: %d | Всего страниц: %d%s\n", ansiCyan+ansiBold, len(names), totalPages, ansiReset)
	for _, b := range names {
		subDir := filepath.Join(baseDir, filepath.FromSlash(strings.ReplaceAll(b, " > ", "/")))
		saved, miss, ranges := FormatMissingPageRanges(subDir, 0)
		if miss > 0 {
			fmt.Printf("  • %s: %s%d стр.%s | %sНе хватает: %s%s\n", b, ansiGreen, saved, ansiReset, ansiYellow, ranges, ansiReset)
		} else {
			fmt.Printf("  • %s: %s%d стр. (полностью)%s\n", b, ansiGreen, saved, ansiReset)
		}
	}
	fmt.Println()
}
