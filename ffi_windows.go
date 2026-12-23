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
// [syscall.Errno]). A name is a bare file name or a full path; a relative path
// is refused. The DLL stays loaded until the process ends.
//
// A bare name loads from the System32 directory only, and so do the DLLs it
// needs.
//
// A full path loads that file. The DLLs it needs are looked for, in this order,
// in the folder that holds it, in the program's folder, in folders the program
// added with AddDllDirectory or SetDllDirectory, and in System32. A library
// that needs a DLL from anywhere else fails to load until its folder is added.
//
// Neither form searches the current directory or PATH, so that a DLL planted
// there cannot be picked up. A DLL the process has already loaded, and one of
// Windows' known DLLs, is used as it is. What a library loads by itself once it
// is running follows its own rules, not these.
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
	// The LOAD_LIBRARY_SEARCH_* flags of LoadLibraryExW. The default folders
	// are the program's, System32 and the ones the program added.
	const (
		searchDLLLoadDir  = 0x00000100
		searchSystem32    = 0x00000800
		searchDefaultDirs = 0x00001000
	)
	flags := uintptr(searchSystem32)
	if strings.ContainsAny(name, `\/:`) {
		if !filepath.IsAbs(name) {
			return 0, errors.New("ffi: " + name + ": a library path must be absolute")
		}
		// LoadLibraryExW asks for backslashes.
		name = filepath.FromSlash(name)
		flags = searchDLLLoadDir | searchDefaultDirs
	}
	p, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return 0, err
	}
	h, _, err := loadLibraryExW.Call(uintptr(unsafe.Pointer(p)), 0, flags)
	if h == 0 {
		return 0, err
	}
	return h, nil
}

// Sym returns the address of an exported symbol of a library from [Open].
func Sym(lib uintptr, name string) (uintptr, error) {
	if !validName(name) {
		return 0, errors.New("ffi: invalid symbol name")
	}
	return syscall.GetProcAddress(syscall.Handle(lib), name)
}
