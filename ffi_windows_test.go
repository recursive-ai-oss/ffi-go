//go:build amd64 || arm64

package ffi

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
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
