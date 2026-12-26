package appxml

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

// FormatMissingPageRanges returns saved count, missing count, and compact missing page ranges (e.g. "2, 5..9, 14").
func FormatMissingPageRanges(dir string, totalPages int) (int, int, string) {
	entries, err := os.ReadDir(dir)
	present := make(map[int]bool, totalPages)
	if err == nil {
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".txt") {
				base := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
				if num, convErr := strconv.Atoi(base); convErr == nil && num >= 1 {
					present[num] = true
				}
			}
		}
	}
	if totalPages < len(present) {
		totalPages = len(present)
	}
	var ranges []string
	miss := 0
	p := 1
	for p <= totalPages {
		if present[p] {
			p++
			continue
		}
		start := p
		for p <= totalPages && !present[p] {
			miss++
			p++
		}
		end := p - 1
		if start == end {
			ranges = append(ranges, strconv.Itoa(start))
		} else {
			ranges = append(ranges, fmt.Sprintf("%d..%d", start, end))
		}
	}
	if len(ranges) == 0 {
		return len(present), 0, "нет (ветка собрана полностью)"
	}
	if len(ranges) > 12 {
		return len(present), miss, strings.Join(ranges[:12], ", ") + fmt.Sprintf(" ... (всего %d стр.)", miss)
	}
	return len(present), miss, strings.Join(ranges, ", ")
}

// IsForumGrabRunning checks whether any forumgrab.exe process is currently active on Windows.
func IsForumGrabRunning() bool {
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
		if name == "forumgrab.exe" {
			return true
		}
		if err := syscall.Process32Next(snap, &entry); err != nil {
			break
		}
	}
	return false
}
