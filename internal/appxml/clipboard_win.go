package appxml

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	modUser32          = syscall.NewLazyDLL("user32.dll")
	modKernel32        = syscall.NewLazyDLL("kernel32.dll")
	procOpenClipboard  = modUser32.NewProc("OpenClipboard")
	procCloseClipboard = modUser32.NewProc("CloseClipboard")
	procEmptyClipboard = modUser32.NewProc("EmptyClipboard")
	procGetClipData    = modUser32.NewProc("GetClipboardData")
	procSetClipData    = modUser32.NewProc("SetClipboardData")
	procGlobalAlloc    = modKernel32.NewProc("GlobalAlloc")
	procGlobalLock     = modKernel32.NewProc("GlobalLock")
	procGlobalUnlock   = modKernel32.NewProc("GlobalUnlock")
	procGlobalSize     = modKernel32.NewProc("GlobalSize")
	procRtlMoveMemory  = modKernel32.NewProc("RtlMoveMemory")
)

const (
	cfUnicodeText = 13
	gmemMoveable  = 0x0002
)

// ReadWindowsClipboardText reads UTF-16 text from the Windows clipboard safely.
func ReadWindowsClipboardText() string {
	r, _, _ := procOpenClipboard.Call(0)
	if r == 0 {
		return ""
	}
	defer func() { _, _, _ = procCloseClipboard.Call() }()

	h, _, _ := procGetClipData.Call(cfUnicodeText)
	if h == 0 {
		return ""
	}
	sz, _, _ := procGlobalSize.Call(h)
	if sz < 2 {
		return ""
	}
	ptr, _, _ := procGlobalLock.Call(h)
	if ptr == 0 {
		return ""
	}
	defer func() { _, _, _ = procGlobalUnlock.Call(h) }()

	buf := make([]uint16, sz/2)
	_, _, _ = procRtlMoveMemory.Call(uintptr(unsafe.Pointer(&buf[0])), ptr, uintptr(len(buf)*2)) // #nosec G103
	return syscall.UTF16ToString(buf)
}

// SetWindowsClipboardText writes UTF-16 text into the Windows clipboard.
func SetWindowsClipboardText(text string) error {
	utf16, err := syscall.UTF16FromString(text)
	if err != nil {
		return err
	}
	r, _, _ := procOpenClipboard.Call(0)
	if r == 0 {
		return fmt.Errorf("не удалось открыть буфер обмена")
	}
	defer func() { _, _, _ = procCloseClipboard.Call() }()

	_, _, _ = procEmptyClipboard.Call()
	byteLen := uintptr(len(utf16) * 2)
	hMem, _, _ := procGlobalAlloc.Call(gmemMoveable, byteLen)
	if hMem == 0 {
		return fmt.Errorf("не удалось выделить память буфера")
	}
	ptr, _, _ := procGlobalLock.Call(hMem)
	if ptr == 0 {
		return fmt.Errorf("не удалось заблокировать память буфера")
	}
	_, _, _ = procRtlMoveMemory.Call(ptr, uintptr(unsafe.Pointer(&utf16[0])), byteLen) // #nosec G103
	_, _, _ = procGlobalUnlock.Call(hMem)

	if setRes, _, _ := procSetClipData.Call(cfUnicodeText, hMem); setRes == 0 {
		return fmt.Errorf("не удалось записать данные в буфер")
	}
	return nil
}
