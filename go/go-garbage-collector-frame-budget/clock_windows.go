package main

import (
	"syscall"
	"time"
	"unsafe"
)

// The clock behind time.Now moves in steps of up to a millisecond on Windows.
// A frame of this program is shorter than that, so ask the precise one.
var (
	kernel32  = syscall.NewLazyDLL("kernel32.dll")
	counter   = kernel32.NewProc("QueryPerformanceCounter")
	frequency = func() (f int64) {
		kernel32.NewProc("QueryPerformanceFrequency").Call(uintptr(unsafe.Pointer(&f)))
		return f
	}()
)

func now() time.Duration {
	var ticks int64
	counter.Call(uintptr(unsafe.Pointer(&ticks)))
	return time.Duration(float64(ticks) / float64(frequency) * float64(time.Second))
}
