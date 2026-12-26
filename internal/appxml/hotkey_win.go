package appxml

import (
	"runtime"
	"time"
)

const (
	vkEscape = 0x1B
	vkF1     = 0x70
)

var procGetAsyncKeyState = modUser32.NewProc("GetAsyncKeyState")

// isKeyDown returns true if the virtual key is currently pressed down.
func isKeyDown(vk int) bool {
	if runtime.GOOS != "windows" {
		return false
	}
	ret, _, _ := procGetAsyncKeyState.Call(uintptr(vk))
	return (ret & 0x8000) != 0
}

// waitDoubleF1OrEsc waits until F1 is pressed twice within 2 seconds (returns true) or Esc is pressed (returns false).
func waitDoubleF1OrEsc() bool {
	prevF1 := isKeyDown(vkF1)
	var firstPress time.Time
	ticker := time.NewTicker(25 * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		if isKeyDown(vkEscape) {
			return false
		}
		curF1 := isKeyDown(vkF1)
		if curF1 && !prevF1 {
			now := time.Now()
			if !firstPress.IsZero() && now.Sub(firstPress) <= 2*time.Second {
				return true
			}
			firstPress = now
		}
		prevF1 = curF1
	}
	return false
}
