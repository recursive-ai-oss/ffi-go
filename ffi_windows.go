//go:build windows && (amd64 || arm64)

package ffi

import (
	"errors"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

// Available reports whether this platform can call C functions.
const Available = true

// Open loads a DLL and returns its handle. It tries the names in order and
// returns the first that loads, or the error of the last (from the loader, a
// [syscall.Errno]). A full path loads that file. A bare name, one without a
// directory, loads from the System32 directory only, as do its dependencies: the
// program's directory, the current directory and PATH are not searched, so that
// a DLL planted there cannot be picked up. A relative path is refused. The DLL
// stays loaded until the process ends.
func Open(names ...string) (uintptr, error) {
	last := errors.New("ffi: no library names given")
	for _, n := range names {
		h, err := loadLibrary(n)
		if err == nil {
			return h, nil
		}
		last = err
	}
	return 0, last
}

// kernel32 is one of the system's known DLLs, which never load from elsewhere.
var loadLibraryExW = syscall.NewLazyDLL("kernel32.dll").NewProc("LoadLibraryExW")

func loadLibrary(name string) (uintptr, error) {
	if !validName(name) {
		return 0, errors.New("ffi: invalid library name")
	}
	if !strings.ContainsAny(name, `\/:`) {
		p, err := syscall.UTF16PtrFromString(name)
		if err != nil {
			return 0, err
		}
		const searchSystem32 = 0x00000800 // LOAD_LIBRARY_SEARCH_SYSTEM32
		h, _, err := loadLibraryExW.Call(uintptr(unsafe.Pointer(p)), 0, searchSystem32)
		if h == 0 {
			return 0, err
		}
		return h, nil
	}
	if !filepath.IsAbs(name) {
		return 0, errors.New("ffi: " + name + ": a library path must be absolute")
	}
	h, err := syscall.LoadLibrary(name)
	return uintptr(h), err
}

// Sym returns the address of an exported symbol of a library from [Open].
func Sym(lib uintptr, name string) (uintptr, error) {
	if !validName(name) {
		return 0, errors.New("ffi: invalid symbol name")
	}
	return syscall.GetProcAddress(syscall.Handle(lib), name)
}
