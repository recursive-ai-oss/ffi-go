//go:build darwin && !ios && arm64

package ffi

import (
	"math"
	"sync"
	"unsafe"
)

// The C library is libSystem, which every Go program on darwin already links; the runtime starts its threads with
// pthread_create and calls libSystem through its own trampolines, so thread-local state is valid on every thread and no
// hook is needed here (RUNTIME.md D1, D2). Symbols are imported by the linker's dynamic-import directive; assembly
// reaches them by name through thunks, since the linker cannot place an imported address in data.
//
//go:cgo_import_dynamic rffi_dlopen dlopen "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic rffi_dlsym dlsym "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic rffi_dlerror dlerror "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic _ _ "/usr/lib/libSystem.B.dylib"

// ffiNReg is the number of integer argument registers (AAPCS64).
const ffiNReg = 8

// ffiSyscall is package syscall's three-argument libc call (runtime/sys_darwin.go, syscall_syscall; syscall/syscall_darwin.go
// keeps the //go:linkname for external users): it enters the system-call state, switches to the thread's system stack,
// and calls fn(a1, a2, a3) with the C ABI (RUNTIME.md D3). It is used to call ffiTramp with the frame as a1; the results
// travel in the frame, so the three results here are ignored.
//
//go:linkname ffiSyscall syscall.syscall
func ffiSyscall(fn, a1, a2, a3 uintptr) (r1, r2, err uintptr)

func ffiTrampAddr() uintptr
func ffiDlopenAddr() uintptr
func ffiDlsymAddr() uintptr
func ffiDlerrorAddr() uintptr

// ffiFrame is the argument block of the assembly trampoline; offsets are fixed in ffi_darwin_arm64.s.
type ffiFrame struct {
	fn     uintptr
	nstack uintptr
	ret    uintptr
	fret   uint64
	ints   [8]uintptr
	flts   [8]uint64
	x8     uintptr // indirect result address (AAPCS64 x8)
	stack  [MaxArgs]uintptr
	fret2  uint64 // d1 after the call (second member of a returned two-double structure)
}

// Frames live on the heap (which does not move) and are reused.
var ffiFrames = sync.Pool{New: func() any { return new(ffiFrame) }}

// callRaw fills a frame and runs the trampoline on the system stack. sret, when not 0, is the address of the memory a
// callee that returns a large aggregate writes it to.
func callRaw(fn uintptr, args []uintptr, floats []float32) uintptr {
	return callRawS(fn, 0, args, floats)
}

func callRawS(fn, sret uintptr, args []uintptr, floats []float32) uintptr {
	f := ffiFrames.Get().(*ffiFrame)
	f.fn = fn
	f.nstack = 0
	f.x8 = sret
	f.ints = [8]uintptr{}
	n := copy(f.ints[:ffiNReg], args)
	if len(args) > n {
		f.nstack = uintptr(copy(f.stack[:], args[n:]))
	}
	f.flts = [8]uint64{}
	for i, v := range floats {
		f.flts[i] = uint64(float32bits(v))
	}
	ffiSyscall(ffiTrampAddr(), uintptr(unsafe.Pointer(f)), 0, 0)
	r := f.ret
	ffiFrames.Put(f)
	return r
}

// CallD is [Call] for a function with float64 arguments (setClearDepth:, an
// MTLClearColor passed as four doubles, a CGSize as two): doubles go to d0-d7
// and args to the integer registers, each in order. It returns the integer
// result register and d0 and d1, which hold a returned double or the two members
// of a returned CGSize (AAPCS64 6.9). Results held in more registers are not
// returned. Any address of Go memory in args must be of pinned memory. CallD
// panics if fn is zero, there are more than [MaxArgs] args or more than 8
// doubles.
func CallD(fn uintptr, args []uintptr, doubles []float64) (r uintptr, d0, d1 float64) {
	if fn == 0 {
		panic("ffi: call of nil function")
	}
	if len(args) > MaxArgs || len(doubles) > maxFloats {
		panic("ffi: too many arguments")
	}
	f := ffiFrames.Get().(*ffiFrame)
	f.fn = fn
	f.nstack = 0
	f.x8 = 0
	f.ints = [8]uintptr{}
	n := copy(f.ints[:ffiNReg], args)
	if len(args) > n {
		f.nstack = uintptr(copy(f.stack[:], args[n:]))
	}
	f.flts = [8]uint64{}
	for i, v := range doubles {
		f.flts[i] = math.Float64bits(v)
	}
	ffiSyscall(ffiTrampAddr(), uintptr(unsafe.Pointer(f)), 0, 0)
	r, d0, d1 = f.ret, math.Float64frombits(f.fret), math.Float64frombits(f.fret2)
	ffiFrames.Put(f)
	return r, d0, d1
}

// CallS is [Call] for a function that returns a structure larger than 16 bytes:
// the address ret travels in x8 (AAPCS64 6.9) and the callee fills the memory
// there. ret must be the address of memory of the size the callee writes, given
// like a pointer argument of Call, in a direct call of CallS. The value CallS returns is whatever the
// callee left in x0 and carries no meaning for such a function. CallS panics if
// fn or ret is zero or there are more than [MaxArgs] args.
//
//go:uintptrescapes
func CallS(fn uintptr, ret uintptr, args ...uintptr) uintptr {
	if fn == 0 || ret == 0 {
		panic("ffi: call of nil function or nil result")
	}
	if len(args) > MaxArgs {
		panic("ffi: too many arguments")
	}
	return callRawS(fn, ret, args, nil)
}
