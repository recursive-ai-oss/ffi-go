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
