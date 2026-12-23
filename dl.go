//go:build (linux && !android && (amd64 || arm64)) || (darwin && !ios && arm64)

package ffi

import (
	"errors"
	"runtime"
	"unsafe"
)

// Available reports whether this platform can call C functions.
const Available = true

// Open loads a shared library and returns its handle. It tries the names in
// order and returns the first that loads, or the loader's error for the last.
// A name with a slash in it is a path; the platform loader searches for any
// other. On macOS give a full path: for a bare name the loader may look in the
// current directory, where anyone who can write there plants a library. The library is loaded with all symbols bound and kept local to it
// (dlopen with RTLD_NOW and RTLD_LOCAL), and stays loaded until the process
// ends.
func Open(names ...string) (uintptr, error) {
	last := errors.New("ffi: no library names given")
	for _, n := range names {
		h, err := dlopen(n)
		if err == nil {
			return h, nil
		}
		last = err
	}
	return 0, last
}

func dlopen(name string) (uintptr, error) {
	if !validName(name) {
		return 0, errors.New("ffi: invalid library name")
	}
	const rtldNow = 2 // without RTLD_GLOBAL the symbols stay local
	// dlerror's message belongs to the thread that called dlopen, and a
	// goroutine may change threads between two calls.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	h := Call(ffiDlopenAddr(), uintptr(unsafe.Pointer(CString(name))), rtldNow)
	if h != 0 {
		return h, nil
	}
	return 0, errors.New("ffi: " + GoString(Call(ffiDlerrorAddr()), 1024))
}

// Sym returns the address of a symbol of a library from [Open].
func Sym(lib uintptr, name string) (uintptr, error) {
	if !validName(name) {
		return 0, errors.New("ffi: invalid symbol name")
	}
	p := Call(ffiDlsymAddr(), lib, uintptr(unsafe.Pointer(CString(name))))
	if p == 0 {
		return 0, errors.New("ffi: symbol not found: " + name)
	}
	return p, nil
}
