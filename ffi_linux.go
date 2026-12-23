//go:build linux && !android && (amd64 || arm64)

package ffi

import (
	"runtime"
	"unsafe"
)

// The C library is linked dynamically so that dlopen exists. Symbols are
// imported by the linker's dynamic-import directive; assembly reaches them by
// name through thunks (the linker cannot put an imported address in data).
// libdl and libpthread are separate files before glibc 2.34 and empty stubs
// afterwards, so naming them keeps older systems working.
//
//go:cgo_import_dynamic rffi_dlopen dlopen "libdl.so.2"
//go:cgo_import_dynamic rffi_dlsym dlsym "libdl.so.2"
//go:cgo_import_dynamic rffi_dlerror dlerror "libdl.so.2"
//go:cgo_import_dynamic rffi_pthread_create pthread_create "libpthread.so.0"
//go:cgo_import_dynamic rffi_pthread_attr_init pthread_attr_init "libpthread.so.0"
//go:cgo_import_dynamic rffi_pthread_attr_getstacksize pthread_attr_getstacksize "libpthread.so.0"
//go:cgo_import_dynamic rffi_pthread_attr_setdetachstate pthread_attr_setdetachstate "libpthread.so.0"
//go:cgo_import_dynamic rffi_pthread_sigmask pthread_sigmask "libpthread.so.0"
//go:cgo_import_dynamic rffi_write write "libc.so.6"
//go:cgo_import_dynamic rffi_abort abort "libc.so.6"
//go:cgo_import_dynamic rffi_nanosleep nanosleep "libc.so.6"
//go:cgo_import_dynamic rffi_clearenv clearenv "libc.so.6"
//go:cgo_import_dynamic rffi_malloc malloc "libc.so.6"
//go:cgo_import_dynamic rffi_free free "libc.so.6"
//go:cgo_import_dynamic rffi_setenv setenv "libc.so.6"
//go:cgo_import_dynamic rffi_unsetenv unsetenv "libc.so.6"
//go:cgo_import_dynamic _ _ "libdl.so.2"
//go:cgo_import_dynamic _ _ "libpthread.so.0"
//go:cgo_import_dynamic _ _ "libc.so.6"

// runtime.cgocall runs fn(arg) on the thread's system stack as a C-ABI call
// while the goroutine counts as being in a system call (runtime/cgocall.go:
// cgocall, marked as a linkname target for external users; it throws unless the
// runtime believes cgo is present, see hooks_linux.go). The pointer
// arguments are uintptr: the frame is a local that cannot move meanwhile (see
// RUNTIME.md F15 and F16).
//
//go:linkname ffiCgocall runtime.cgocall
func ffiCgocall(fn, arg uintptr) int32

func ffiTrampAddr() uintptr
func ffiDlopenAddr() uintptr
func ffiDlsymAddr() uintptr
func ffiDlerrorAddr() uintptr

// callRaw fills a frame and enters the trampoline through runtime.cgocall
// (F15). The frame is a local: after this function's prologue nothing can move
// it, because cgocall and the code between are nosplit and a goroutine in a cgo
// call is never shrunk (F16); pointers inside args were kept on the heap by
// Call's directive.
func callRaw(fn uintptr, args []uintptr, floats []float32) uintptr {
	var f ffiFrame
	f.fill(ffiNReg, fn, args, floats)
	tramp := ffiTrampAddr() // before &f is taken: no call may sit between that and the cgocall
	ffiCgocall(tramp, uintptr(unsafe.Pointer(&f)))
	r := f.ret
	runtime.KeepAlive(&f)
	return r
}
