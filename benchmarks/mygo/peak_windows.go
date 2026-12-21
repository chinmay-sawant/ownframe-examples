//go:build windows

package main

import (
	"syscall"
	"unsafe" //nolint:depguard // Windows psapi shim, like desktop-cat/nowplaying
)

// processMemoryCounters mirrors PROCESS_MEMORY_COUNTERS from psapi.h.
type processMemoryCounters struct {
	cb                         uint32
	pageFaultCount             uint32
	peakWorkingSetSize         uintptr
	workingSetSize             uintptr
	quotaPeakPagedPoolUsage    uintptr
	quotaPagedPoolUsage        uintptr
	quotaPeakNonPagedPoolUsage uintptr
	quotaNonPagedPoolUsage     uintptr
	pagefileUsage              uintptr
	peakPagefileUsage          uintptr
}

const bytesPerKiB = 1024

// peakRSSKB returns the peak working set of this process in KiB, the Windows
// counterpart of the max RSS that /usr/bin/time reports on Linux. It returns 0
// when the call fails.
func peakRSSKB() uint64 {
	proc := syscall.NewLazyDLL("psapi.dll").NewProc("GetProcessMemoryInfo")

	handle, err := syscall.GetCurrentProcess()
	if err != nil {
		return 0
	}

	var counters processMemoryCounters
	counters.cb = uint32(unsafe.Sizeof(counters))

	//nolint:gosec // the pointer targets a local struct that outlives the call
	if ok, _, _ := proc.Call(uintptr(handle), uintptr(unsafe.Pointer(&counters)), uintptr(counters.cb)); ok == 0 {
		return 0
	}

	return uint64(counters.peakWorkingSetSize) / bytesPerKiB
}
