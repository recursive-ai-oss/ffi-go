//go:build (linux && !android && (amd64 || arm64)) || (windows && (amd64 || arm64)) || (darwin && !ios && arm64)

package ffi

import (
	"runtime"
	"testing"
	"unsafe"
)

// cLibrary (one per platform) has strlen, malloc and free.
func openC(t *testing.T) uintptr {
	t.Helper()
	lib, err := Open(cLibrary)
	if err != nil {
		t.Fatal(err)
	}
	return lib
}

func mustSym(t *testing.T, lib uintptr, name string) uintptr {
	t.Helper()
	p, err := Sym(lib, name)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestCall(t *testing.T) {
	strlen := mustSym(t, openC(t), "strlen")
	if n := Call(strlen, uintptr(unsafe.Pointer(CString("hello, world")))); n != 12 {
		t.Fatalf("strlen = %d", n)
	}
	// Addresses of pinned memory may be forwarded from a slice.
	s := CString("pinned")
	var pin runtime.Pinner
	pin.Pin(s)
	defer pin.Unpin()
	args := []uintptr{uintptr(unsafe.Pointer(s))}
	if n := Call(strlen, args...); n != 6 {
		t.Fatalf("strlen from a slice = %d", n)
	}
	if n := CallF(strlen, args, nil); n != 6 {
		t.Fatalf("CallF = %d", n)
	}
}

// CallF with pinned memory is the form for a hot path: it does not allocate.
func TestCallFDoesNotAllocate(t *testing.T) {
	strlen := mustSym(t, openC(t), "strlen")
	s := CString("abc")
	var pin runtime.Pinner
	pin.Pin(s)
	defer pin.Unpin()
	args := []uintptr{uintptr(unsafe.Pointer(s))}
	if n := testing.AllocsPerRun(100, func() { CallF(strlen, args, nil) }); n != 0 {
		t.Errorf("CallF allocates %v times", n)
	}
}

func TestForeignMemory(t *testing.T) {
	lib := openC(t)
	malloc, free := mustSym(t, lib, "malloc"), mustSym(t, lib, "free")
	p := Call(malloc, 8)
	if p == 0 {
		t.Fatal("malloc failed")
	}
	defer Call(free, p)
	b := Bytes(p, 8)
	copy(b, "abcdef\x00z")
	if got := *(*byte)(Ptr(p + 7)); len(b) != 8 || cap(b) != 8 || got != 'z' {
		t.Fatalf("Bytes does not view the memory: len %d cap %d last %q", len(b), cap(b), got)
	}
	if got := GoString(p, 100); got != "abcdef" {
		t.Fatalf("GoString = %q", got)
	}
}

func TestOpenAndSym(t *testing.T) {
	lib := openC(t)
	if _, err := Sym(lib, "no_such_symbol_here"); err == nil {
		t.Error("missing symbol found")
	}
	if _, err := Open("no_such_library_here", cLibrary); err != nil {
		t.Errorf("second name not tried: %v", err)
	}
	for _, names := range [][]string{nil, {""}, {cLibrary + "\x00x"}, {"no_such_library_here"}} {
		if h, err := Open(names...); err == nil || h != 0 {
			t.Errorf("Open(%q) = %#x, %v", names, h, err)
		}
	}
	for _, name := range []string{"", "strlen\x00x"} {
		if _, err := Sym(lib, name); err == nil {
			t.Errorf("Sym(%q) succeeded", name)
		}
	}
}

func TestCallPanics(t *testing.T) {
	strlen := mustSym(t, openC(t), "strlen")
	for name, f := range map[string]func(){
		"nil function":    func() { Call(0) },
		"nil in CallF":    func() { CallF(0, nil, nil) },
		"too many args":   func() { Call(strlen, make([]uintptr, MaxArgs+1)...) },
		"too many floats": func() { CallF(strlen, nil, make([]float32, 9)) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: no panic", name)
				}
			}()
			f()
		}()
	}
}
