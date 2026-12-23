// Package ffi calls C functions in system shared libraries without cgo.
//
// It is shared by the modules under recursiveai.org/go and only they can import
// it. One copy matters: on Linux it plays the part of runtime/cgo, and a
// program cannot link two packages that do.
//
// # Platforms
//
// [Available] is true on linux/amd64, linux/arm64, darwin/arm64 (macOS, not
// iOS), windows/amd64 and windows/arm64. Elsewhere, Android and iOS included,
// every function still exists, except [CallD] and [CallS], which are declared
// for macOS only: [Open] and [Sym] return [ErrUnsupported], and [Call] and
// [CallF] panic, as there is no function they could be given.
//
// On Linux importing the package is enough to change the program, whether or not
// it calls anything: the executable is linked dynamically against glibc, and
// built without cgo it tells the Go runtime that the C library makes the
// threads, so that C code finds valid thread-local storage on every one. That
// also makes [os.Setenv] and [os.Unsetenv] reach the C library's environment,
// as in a cgo program. On macOS the runtime already works that way, and on
// Windows the standard library's system calls are used.
//
// The facts about the Go runtime that this rests on, and the releases they were
// checked against, are in RUNTIME.md.
//
// # Pointers
//
// A pointer to Go memory is passed to [Call] as uintptr(unsafe.Pointer(p))
// written in the call's argument list, which keeps what it points to on the
// heap, and so in place, until the call returns. The compiler does this only for
// a direct call, ffi.Call(...): through a function value or a method value
// (f := ffi.Call) it cannot see the rule, and a pointee on the stack may move.
// Addresses that travel any other way, held in a variable or a slice first, get no such protection: the memory
// must be pinned with a [runtime.Pinner] or not be Go memory. The same holds
// for memory that holds Go pointers and for memory the callee keeps after it
// returns.
//
// # C functions cannot call Go
//
// The package offers no callbacks from C into Go.
package ffi

import "errors"

// ErrUnsupported is returned where the platform has no call mechanism.
var ErrUnsupported = errors.New("ffi: unsupported platform")
