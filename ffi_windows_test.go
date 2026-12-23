//go:build amd64 || arm64

package ffi

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

const cLibrary = "ucrtbase.dll"

func TestOpenPath(t *testing.T) {
	path := filepath.Join(os.Getenv("SystemRoot"), "System32", cLibrary)
	if _, err := Open(path); err != nil {
		t.Fatalf("Open(%q): %v", path, err)
	}
}

// GdipSetPenWidth takes a pointer and then a float, the order CallF serves.
func TestFloatArg(t *testing.T) {
	lib, err := Open("gdiplus.dll")
	if err != nil {
		t.Fatal(err)
	}
	var (
		startup = mustSym(t, lib, "GdiplusStartup")
		shut    = mustSym(t, lib, "GdiplusShutdown")
		create  = mustSym(t, lib, "GdipCreatePen1")
		destroy = mustSym(t, lib, "GdipDeletePen")
		set     = mustSym(t, lib, "GdipSetPenWidth")
		get     = mustSym(t, lib, "GdipGetPenWidth")
	)
	var pin runtime.Pinner
	defer pin.Unpin()
	token, pen, width := new(uintptr), new(uintptr), new(float32)
	// GdiplusStartupInput: version 1, no debug callback, no options.
	input := &[3]uintptr{1}
	pin.Pin(pen)
	if r := Call(startup, uintptr(unsafe.Pointer(token)), uintptr(unsafe.Pointer(input)), 0); uint32(r) != 0 {
		t.Fatalf("GdiplusStartup = %d", uint32(r))
	}
	defer Call(shut, *token)
	// The width is passed as integer zero and replaced below; 2 is UnitPixel.
	if r := Call(create, 0xff000000, 0, 2, uintptr(unsafe.Pointer(pen))); uint32(r) != 0 {
		t.Fatalf("GdipCreatePen1 = %d", uint32(r))
	}
	defer Call(destroy, *pen)
	if r := CallF(set, []uintptr{*pen}, []float32{3.75}); uint32(r) != 0 {
		t.Fatalf("GdipSetPenWidth = %d", uint32(r))
	}
	if r := Call(get, *pen, uintptr(unsafe.Pointer(width))); uint32(r) != 0 || *width != 3.75 {
		t.Fatalf("GdipGetPenWidth = %d, width %v", uint32(r), *width)
	}
}

// A library that lies where Windows would look by default, beside the program or
// in the current directory, is not loaded by its bare name.
func TestOpenBareNameIsSystem32Only(t *testing.T) {
	dll, err := os.ReadFile(filepath.Join(os.Getenv("SystemRoot"), "System32", "version.dll"))
	if err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	const name = "ffi_planted_test.dll"
	current := t.TempDir()
	beside := filepath.Join(filepath.Dir(exe), name)
	for _, path := range []string{beside, filepath.Join(current, name)} {
		if err := os.WriteFile(path, dll, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() { os.Remove(beside) }) // fails while loaded, and the directory is temporary
	t.Chdir(current)
	for _, refused := range []string{name, `.\` + name, "./" + name} {
		if _, err := Open(refused); err == nil {
			t.Errorf("Open(%q) loaded a planted library", refused)
		}
	}
	if _, err := Open(beside); err != nil {
		t.Errorf("full path: %v", err)
	}
}

// What a DLL given by its full path needs is found beside it, beside the
// program or in a folder the program added, never in the current directory or
// PATH.
func TestOpenPathDependencies(t *testing.T) {
	// The dependency is a copy of a system DLL under a name of its own; the DLL
	// that needs it is put together here, so the test takes no compiler.
	system, err := os.ReadFile(filepath.Join(os.Getenv("SystemRoot"), "System32", "version.dll"))
	if err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// Not t.TempDir: a loaded DLL cannot be removed, which would fail the test.
	folder := func() string {
		dir, err := os.MkdirTemp("", "ffi")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.RemoveAll(dir) })
		return dir
	}
	for _, c := range []struct {
		where string
		found bool
		put   func(t *testing.T, own string) string // the folder for the dependency
	}{
		{"current directory", false, func(t *testing.T, _ string) string {
			dir := folder()
			t.Chdir(dir)
			return dir
		}},
		{"PATH", false, func(t *testing.T, _ string) string {
			dir := folder()
			t.Setenv("PATH", dir+";"+os.Getenv("PATH"))
			return dir
		}},
		{"beside the DLL", true, func(_ *testing.T, own string) string { return own }},
		{"beside the program", true, func(*testing.T, string) string { return filepath.Dir(exe) }},
		{"added folder", true, func(t *testing.T, _ string) string {
			dir := folder()
			addDLLDirectory(t, dir)
			return dir
		}},
	} {
		t.Run(c.where, func(t *testing.T) {
			// A name not used before: a DLL once loaded is found by name alone.
			dep := fmt.Sprintf("ffi_dep_%x.dll", time.Now().UnixNano())
			own := folder()
			dll := filepath.Join(own, "ffi_needs.dll")
			if err := os.WriteFile(dll, dllImporting(dep, "GetFileVersionInfoSizeW"), 0o600); err != nil {
				t.Fatal(err)
			}
			placed := filepath.Join(c.put(t, own), dep)
			if err := os.WriteFile(placed, system, 0o600); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { os.Remove(placed) }) // fails while loaded
			_, err := Open(filepath.ToSlash(dll))
			const moduleNotFound = syscall.Errno(126)
			switch {
			case c.found && err != nil:
				t.Errorf("Open: %v", err)
			case !c.found && !errors.Is(err, moduleNotFound):
				t.Errorf("Open: %v, want the dependency not found", err)
			}
		})
	}
}

func addDLLDirectory(t *testing.T, dir string) {
	kernel32, err := Open("kernel32.dll")
	if err != nil {
		t.Fatal(err)
	}
	p, err := syscall.UTF16PtrFromString(dir)
	if err != nil {
		t.Fatal(err)
	}
	remove := mustSym(t, kernel32, "RemoveDllDirectory")
	cookie := Call(mustSym(t, kernel32, "AddDllDirectory"), uintptr(unsafe.Pointer(p)))
	if cookie == 0 {
		t.Fatal("AddDllDirectory failed")
	}
	t.Cleanup(func() { Call(remove, cookie) })
}

// dllImporting returns a DLL without code that imports one function from dep:
// the headers and one section holding the import table, as Microsoft's PE
// format documentation lays them out.
func dllImporting(dep, function string) []byte {
	machine := uint16(0x8664)
	if runtime.GOARCH == "arm64" {
		machine = 0xaa64
	}
	b := make([]byte, 0x400)
	put16 := func(at int, v uint16) { binary.LittleEndian.PutUint16(b[at:], v) }
	put32 := func(at int, v uint32) { binary.LittleEndian.PutUint32(b[at:], v) }
	copy(b, "MZ")
	put32(0x3c, 0x40)
	copy(b[0x40:], "PE")

	const coff = 0x44
	put16(coff, machine)
	put16(coff+2, 1)       // sections
	put16(coff+16, 240)    // size of the optional header
	put16(coff+18, 0x2022) // executable, large address aware, DLL

	const opt = coff + 20
	put16(opt, 0x20b)           // PE32+
	put32(opt+28, 1)            // image base 0x1_8000_0000, high half
	put32(opt+24, 0x80000000)   // and low
	put32(opt+32, 0x1000)       // section alignment
	put32(opt+36, 0x200)        // file alignment
	put16(opt+40, 6)            // operating system version
	put16(opt+48, 6)            // subsystem version
	put32(opt+56, 0x2000)       // size of the image
	put32(opt+60, 0x200)        // size of the headers
	put16(opt+68, 2)            // subsystem: GUI
	put16(opt+70, 0x0140)       // dynamic base, no execute
	put32(opt+108, 16)          // data directories
	put32(opt+112+1*8, 0x1000)  // import table
	put32(opt+112+1*8+4, 40)    //
	put32(opt+112+12*8, 0x1100) // import address table
	put32(opt+112+12*8+4, 16)   //

	const section = opt + 240
	copy(b[section:], ".idata")
	put32(section+8, 0x200)       // size in memory
	put32(section+12, 0x1000)     // address
	put32(section+16, 0x200)      // size in the file
	put32(section+20, 0x200)      // place in the file
	put32(section+36, 0xc0000040) // initialized data, read, write

	const data = 0x200     // at address 0x1000
	put32(data, 0x1080)    // import lookup table
	put32(data+12, 0x1180) // name of the DLL
	put32(data+16, 0x1100) // import address table
	put32(data+0x80, 0x1140)
	put32(data+0x100, 0x1140)
	copy(b[data+0x142:], function) // after a two-byte hint
	copy(b[data+0x180:], dep)
	return b
}
