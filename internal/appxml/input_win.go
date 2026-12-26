package appxml

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

const (
	vkReturn    = 0x0D
	vkControl   = 0x11
	vkMenu      = 0x12
	vkLeft      = 0x25
	vkUp        = 0x26
	vkRight     = 0x27
	vkDown      = 0x28
	vkKeyA      = 0x41
	vkKeyC      = 0x43
	vkKeyD      = 0x44
	vkKeyS      = 0x53
	vkKeyV      = 0x56
	vkKeyW      = 0x57
	vkF6        = 0x75
	keyeventfUp = 0x0002
)

func hasCtrlOrAltModifier() bool {
	return isKeyDown(vkControl) || isKeyDown(vkMenu)
}

func exitViewSourceToNormalURL(rawURL string) bool {
	clean := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(rawURL), "view-source:"))
	if !strings.HasPrefix(clean, "http://") && !strings.HasPrefix(clean, "https://") {
		return false
	}
	if err := SetWindowsClipboardText(clean); err != nil {
		return false
	}
	pressKey(vkF6)
	if !sleepWithEsc(120 * time.Millisecond) {
		return false
	}
	pressCombo(vkControl, vkKeyV)
	if !sleepWithEsc(120 * time.Millisecond) {
		return false
	}
	pressKey(vkReturn)
	return true
}

var (
	procKeybdEvent = modUser32.NewProc("keybd_event")
	reStartParam   = regexp.MustCompile(`([?&])start=\d+`)
)

func pressKey(vk byte) {
	if runtime.GOOS != "windows" {
		return
	}
	_, _, _ = procKeybdEvent.Call(uintptr(vk), 0, 0, 0)
	time.Sleep(25 * time.Millisecond)
	_, _, _ = procKeybdEvent.Call(uintptr(vk), 0, keyeventfUp, 0)
}

func pressCombo(mod byte, vk byte) {
	if runtime.GOOS != "windows" {
		return
	}
	_, _, _ = procKeybdEvent.Call(uintptr(mod), 0, 0, 0)
	time.Sleep(25 * time.Millisecond)
	_, _, _ = procKeybdEvent.Call(uintptr(vk), 0, 0, 0)
	time.Sleep(25 * time.Millisecond)
	_, _, _ = procKeybdEvent.Call(uintptr(vk), 0, keyeventfUp, 0)
	time.Sleep(25 * time.Millisecond)
	_, _, _ = procKeybdEvent.Call(uintptr(mod), 0, keyeventfUp, 0)
}

// sleepWithEsc pauses for d while polling Esc every 25ms; returns false if Esc was pressed.
func sleepWithEsc(d time.Duration) bool {
	end := time.Now().Add(d)
	for time.Now().Before(end) {
		if isKeyDown(vkEscape) {
			return false
		}
		time.Sleep(25 * time.Millisecond)
	}
	return !isKeyDown(vkEscape)
}

// waitEscRelease blocks until the Esc key is released so a single press does not trigger twice.
func waitEscRelease() {
	for isKeyDown(vkEscape) {
		time.Sleep(25 * time.Millisecond)
	}
}

func loadGrabSortParams() (string, string) {
	p := filepath.Join(resolveProjectRoot(), "local_data", "textdata", "grab_sort.json")
	raw, err := os.ReadFile(p)
	if err != nil {
		return "2", ""
	}
	var cfg struct {
		Sort  string `json:"sort"`
		Order string `json:"order"`
	}
	if json.Unmarshal(raw, &cfg) != nil {
		return "2", ""
	}
	return strings.TrimSpace(cfg.Sort), strings.TrimSpace(cfg.Order)
}

// buildForumPageURL returns the forum topic/section URL for 1-based pageNum (page 1 has no start param, page N adds start=(N-1)*50).
func buildForumPageURL(rawURL string, pageNum int) string {
	clean := strings.TrimSpace(rawURL)
	clean = reStartParam.ReplaceAllString(clean, "$1")
	clean = strings.ReplaceAll(clean, "?&", "?")
	clean = strings.ReplaceAll(clean, "&&", "&")
	clean = strings.TrimRight(clean, "?&")
	if strings.Contains(strings.ToLower(clean), "/forum/viewforum.php") && !strings.Contains(clean, "sort=") && !strings.Contains(clean, "order=") {
		s, o := loadGrabSortParams()
		if s != "" {
			sep := "?"
			if strings.Contains(clean, "?") {
				sep = "&"
			}
			clean += sep + "sort=" + s
		}
		if o != "" {
			sep := "?"
			if strings.Contains(clean, "?") {
				sep = "&"
			}
			clean += sep + "order=" + o
		}
	}
	if pageNum <= 1 {
		return clean
	}
	offset := (pageNum - 1) * 50
	sep := "?"
	if strings.Contains(clean, "?") {
		sep = "&"
	}
	return fmt.Sprintf("%s%sstart=%d", clean, sep, offset)
}
