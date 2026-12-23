package ffi

import (
	"sync"
	"syscall"
	"unsafe"
)

func ffiTrampAddr() uintptr

// Frames live on the heap (which does not move) and are reused.
var ffiFrames = sync.Pool{New: func() any { return new(ffiFrame) }}

func callRaw(fn uintptr, args []uintptr, floats []float32) uintptr {
	if len(floats) == 0 {
		r, _, _ := syscall.SyscallN(fn, args...)
		return r
	}
	// The standard library loads no floating-point registers on arm64, so the
	// call goes through our own trampoline.
	f := ffiFrames.Get().(*ffiFrame)
	f.fill(8, fn, args, floats)
	syscall.SyscallN(ffiTrampAddr(), uintptr(unsafe.Pointer(f)))
	r := f.ret
	ffiFrames.Put(f)
	return r
}
