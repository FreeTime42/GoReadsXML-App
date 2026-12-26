package appxml

import (
	"syscall"
	"unsafe"
)

type memoryStatusEx struct {
	dwLength                uint32
	dwMemoryLoad            uint32
	ullTotalPhys            uint64
	ullAvailPhys            uint64
	ullTotalPageFile        uint64
	ullAvailPageFile        uint64
	ullTotalVirtual         uint64
	ullAvailVirtual         uint64
	ullAvailExtendedVirtual uint64
}

var (
	kernel32DLL         = syscall.NewLazyDLL("kernel32.dll")
	procGlobalMemStatEx = kernel32DLL.NewProc("GlobalMemoryStatusEx")
)

// getAvailablePhysicalRAMBytes returns strictly available physical RAM in bytes (excluding page file).
func getAvailablePhysicalRAMBytes() uint64 {
	var ms memoryStatusEx
	ms.dwLength = uint32(unsafe.Sizeof(ms))
	ret, _, _ := procGlobalMemStatEx.Call(uintptr(unsafe.Pointer(&ms))) // #nosec G103
	if ret == 0 || ms.ullAvailPhys == 0 {
		return 8 * 1024 * 1024 * 1024
	}
	return ms.ullAvailPhys
}

// calcAdaptiveSliceLimits calculates floating branch flush threshold (1..12 MB) and Go heap limit from free physical RAM.
func calcAdaptiveSliceLimits() (chunkBytes int, heapLimit int64) {
	avail := getAvailablePhysicalRAMBytes()
	availGB := float64(avail) / (1024 * 1024 * 1024)
	chunkMB := min(max(int(availGB*0.25), 1), 12)
	chunkBytes = chunkMB * 1024 * 1024

	lim := int64(min(avail/16, 1<<40))
	heapLimit = min(max(lim, 250<<20), 1100<<20)
	return chunkBytes, heapLimit
}
