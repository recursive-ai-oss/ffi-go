package ffi

import (
	"math"
	"runtime"
	"strings"
	"unsafe"
)

// MaxArgs is the largest number of integer-class arguments that [Call],
// [CallF] and, on macOS, CallD and CallS accept. It may grow and will not
// shrink below 22.
const MaxArgs = 22

// maxFloats is the number of floating-point argument registers.
const maxFloats = 8

// Ptr converts an address held as a uintptr to an unsafe.Pointer. The address
// must be of memory that does not move: memory from C, or pinned Go memory.
func Ptr(p uintptr) unsafe.Pointer { return *(*unsafe.Pointer)(unsafe.Pointer(&p)) }

// CString returns a NUL-terminated copy of s in Go memory, as a C string
// argument: pass uintptr(unsafe.Pointer(CString(s))) in the argument list of
// [Call], or pin it. C sees s only up to its first NUL byte.
func CString(s string) *byte {
	b := make([]byte, len(s)+1)
	copy(b, s)
	return &b[0]
}

// GoString copies the NUL-terminated string at p. It reads at most max bytes,
// so that a missing terminator cannot run away, and returns those max bytes if
// it finds none. A zero p or a max of 0 or less gives "".
func GoString(p uintptr, max int) string {
	if p == 0 {
		return ""
	}
	n := 0
	for n < max && *(*byte)(unsafe.Add(Ptr(p), n)) != 0 {
		n++
	}
	return string(unsafe.Slice((*byte)(Ptr(p)), n))
}

// Bytes returns the n bytes at p as a slice that shares their memory, so it is
// valid only as long as whoever owns the memory keeps it. A zero p or a zero n
// gives nil. It panics if n is negative and p is not zero.
func Bytes(p uintptr, n int) []byte {
	if p == 0 || n == 0 {
		return nil
	}
	return unsafe.Slice((*byte)(Ptr(p)), n)
}

// Call calls the C function at fn with integer or pointer arguments and returns
// the integer result register. A result narrower than a register leaves its
// upper bits undefined, and a floating-point result is not returned. The callee
// must not be variadic with floating-point arguments, and on macOS arm64 must
// not be variadic at all, as variadic arguments travel differently there.
//
// A pointer to Go memory is passed as uintptr(unsafe.Pointer(p)) written in
// the argument list; see the package documentation. Addresses of pinned or C
// memory may also be forwarded from a slice, as args...
//
// The call runs on the thread's system stack while the goroutine counts as
// being in a system call, so it may block. Call allocates its argument list;
// [CallF] does not. The thread's error state (errno,
// GetLastError) is not returned. Call panics if fn is zero or there are more
// than [MaxArgs] arguments.
//
// The directive below (cmd/compile documents it for low-level system call
// code) makes the compiler keep such pointees on the heap: without it one on
// the goroutine stack could be moved by stack growth in the callee's prologue,
// after the address was taken, leaving C writing to a dead stack.
//
//go:uintptrescapes
func Call(fn uintptr, args ...uintptr) uintptr {
	if fn == 0 {
		panic("ffi: call of nil function")
	}
	if len(args) > MaxArgs {
		panic("ffi: too many arguments")
	}
	r := callRaw(fn, args, nil)
	runtime.KeepAlive(args)
	return r
}

// CallF is [Call] for a function whose declaration lists its integer and
// pointer arguments first and then float arguments (as vkCmdSetDepthBias
// does).
//
// The slices hide the addresses in args from the compiler, so any address of Go
// memory in args must be of pinned memory. CallF does not allocate. It panics
// if fn is zero, there are more than [MaxArgs] args or more than 8 floats.
func CallF(fn uintptr, args []uintptr, floats []float32) uintptr {
	if fn == 0 {
		panic("ffi: call of nil function")
	}
	if len(args) > MaxArgs || len(floats) > maxFloats {
		panic("ffi: too many arguments")
	}
	r := callRaw(fn, args, floats)
	runtime.KeepAlive(args)
	return r
}

func float32bits(f float32) uintptr { return uintptr(math.Float32bits(f)) }

// validName reports whether s can be handed to the loader as it stands: an
// empty name means the program itself to dlopen, and a NUL byte would cut the
// name short.
func validName(s string) bool { return s != "" && strings.IndexByte(s, 0) < 0 }
