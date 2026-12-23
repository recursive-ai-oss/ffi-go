//go:build windows && (amd64 || arm64)

package ffi

import (
	"errors"
	"syscall"
)

// Available reports whether this platform can call C functions.
const Available = true

// Open loads a DLL and returns its handle. It tries the names in order and
// returns the first that loads, or the loader's error (a [syscall.Errno]) for
// the last. A full path loads that file; a bare name is searched for as
// LoadLibrary does, the program's own directory first. The DLL stays loaded
// until the process ends.
func Open(names ...string) (uintptr, error) {
	last := errors.New("ffi: no library names given")
	for _, n := range names {
		if !validName(n) {
			last = errors.New("ffi: invalid library name")
			continue
		}
		h, err := syscall.LoadLibrary(n)
		if err == nil {
			return uintptr(h), nil
		}
		last = err
	}
	return 0, last
}

// Sym returns the address of an exported symbol of a library from [Open].
func Sym(lib uintptr, name string) (uintptr, error) {
	if !validName(name) {
		return 0, errors.New("ffi: invalid symbol name")
	}
	return syscall.GetProcAddress(syscall.Handle(lib), name)
}
