//go:build (linux && !android && (amd64 || arm64)) || (darwin && !ios && arm64)

package ffi

import (
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"unsafe"
)

// All MaxArgs arguments arrive, those on the stack included. snprintf is
// variadic: on macOS arm64 its variadic arguments are all on the stack, so the
// integer registers left over are filled with arguments it does not read.
func TestMaxArgs(t *testing.T) {
	snprintf := mustSym(t, openC(t), "snprintf")
	buf := make([]byte, 256)
	var pin runtime.Pinner
	pin.Pin(&buf[0])
	defer pin.Unpin()
	format := CString(strings.Repeat("%d ", MaxArgs-3-variadicPad))
	pin.Pin(format)
	args := []uintptr{uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), uintptr(unsafe.Pointer(format))}
	args = append(args, make([]uintptr, variadicPad)...)
	var want strings.Builder
	for i := 1; len(args) < MaxArgs; i++ {
		args = append(args, uintptr(i))
		want.WriteString(strconv.Itoa(i) + " ")
	}
	n := int(Call(snprintf, args...))
	if got := string(buf[:min(n, len(buf))]); got != want.String() {
		t.Fatalf("got %q, want %q", got, want.String())
	}
}

// Floats go to the floating-point registers, counted apart from the integers.
func TestFloatArg(t *testing.T) {
	modff := mustSym(t, openC(t), "modff")
	ip := new(float32)
	var pin runtime.Pinner
	pin.Pin(ip)
	defer pin.Unpin()
	CallF(modff, []uintptr{uintptr(unsafe.Pointer(ip))}, []float32{3.75})
	if *ip != 3 {
		t.Fatalf("integral part %v", *ip)
	}
}

// The loader's message belongs to the thread that asked, so each failure must
// report its own library however many goroutines are failing at once.
func TestOpenErrorIsItsOwn(t *testing.T) {
	var wg sync.WaitGroup
	for g := range 4 * runtime.GOMAXPROCS(0) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 200 {
				name := "/no/such/lib" + strconv.Itoa(g) + "_" + strconv.Itoa(i) + "."
				_, err := Open(name)
				if err == nil || !strings.Contains(err.Error(), name) {
					t.Errorf("Open(%q): %v", name, err)
					return
				}
			}
		}()
	}
	wg.Wait()
}

// A pointer argument must stay valid even when the callee's prologue grows the
// goroutine stack: the address is taken before the call, and Call's directive
// keeps the target on the heap. Each fresh goroutine recurses to a different
// depth first, so across the depths the stack limit falls inside the
// prologues of Call and its callees.
func TestPointerArgumentSurvivesStackGrowth(t *testing.T) {
	timeFn := mustSym(t, openC(t), "time") // time(time_t *p) stores through p
	var wg sync.WaitGroup
	bad := make(chan int, 1024)
	for depth := range 600 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if !callAtDepth(depth, timeFn) {
				bad <- depth
			}
		}()
	}
	wg.Wait()
	close(bad)
	for depth := range bad {
		t.Errorf("result lost at recursion depth %d", depth)
	}
}

//go:noinline
func callAtDepth(n int, timeFn uintptr) bool {
	var pad [48]byte
	pad[n%48] = byte(n)
	if n > 0 {
		return callAtDepth(n-1, timeFn) && pad[n%48] == byte(n)
	}
	var stamp int64
	Call(timeFn, uintptr(unsafe.Pointer(&stamp)))
	return stamp != 0
}
