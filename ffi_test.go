package ffi

import (
	"errors"
	"runtime"
	"testing"
	"unsafe"
)

// What does not call C behaves the same on every platform.
func TestConversions(t *testing.T) {
	if MaxArgs < 22 {
		t.Errorf("MaxArgs = %d, must not drop below 22", MaxArgs)
	}
	if GoString(0, 10) != "" || Bytes(0, 10) != nil {
		t.Error("a zero address is not empty")
	}
	s := []byte("abc\x00def")
	var pin runtime.Pinner
	pin.Pin(&s[0])
	defer pin.Unpin()
	p := uintptr(unsafe.Pointer(&s[0]))
	for max, want := range map[int]string{-1: "", 0: "", 2: "ab", 3: "abc", 7: "abc"} {
		if got := GoString(p, max); got != want {
			t.Errorf("GoString(p, %d) = %q, want %q", max, got, want)
		}
	}
	if Bytes(p, 0) != nil || string(Bytes(p, 3)) != "abc" {
		t.Error("Bytes does not view the memory")
	}
	c := CString("abc\x00def")
	if got := unsafe.Slice(c, 8); string(got) != "abc\x00def\x00" {
		t.Errorf("CString = %q", got)
	}
	if Ptr(0) != nil {
		t.Error("Ptr(0) is not nil")
	}
}

func TestUnsupported(t *testing.T) {
	if Available {
		t.Skip("this platform is supported")
	}
	if _, err := Open("libc.so.6"); !errors.Is(err, ErrUnsupported) {
		t.Errorf("Open: %v", err)
	}
	if _, err := Sym(1, "strlen"); !errors.Is(err, ErrUnsupported) {
		t.Errorf("Sym: %v", err)
	}
	for name, f := range map[string]func(){"Call": func() { Call(1) }, "CallF": func() { CallF(1, nil, nil) }} {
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

// A copy of constant size from a computed address: with Ptr inlined,
// Go 1.25 and 1.26 fail to compile this ("disjointTypes: one of arguments is
// not a pointer").
func copyOut(p uintptr) (d [64]byte) {
	copy(d[:], unsafe.Slice((*byte)(Ptr(p+8)), len(d)))
	return d
}

func TestCopyFromPtrCompiles(t *testing.T) {
	s := make([]byte, 72)
	s[8], s[71] = 1, 2
	var pin runtime.Pinner
	pin.Pin(&s[0])
	defer pin.Unpin()
	if d := copyOut(uintptr(unsafe.Pointer(&s[0]))); d[0] != 1 || d[63] != 2 {
		t.Errorf("copied %v", d)
	}
}
