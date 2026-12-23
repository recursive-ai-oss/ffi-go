//go:build darwin && !ios && arm64

package ffi

import (
	"runtime"
	"sync"
	"testing"
	"unsafe"
)

// Threads: the runtime makes its own with pthread_create, and C code must find valid thread state on every one.
func TestManyThreads(t *testing.T) {
	lib := openC(t)
	self := mustSym(t, lib, "pthread_self")
	var mu sync.Mutex
	seen := map[uintptr]bool{}
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			for j := 0; j < 50; j++ {
				p := Call(self)
				mu.Lock()
				seen[p] = true
				mu.Unlock()
				runtime.Gosched()
			}
		}()
	}
	wg.Wait()
	if len(seen) < 8 {
		t.Fatalf("only %d distinct threads", len(seen))
	}
}

// A double argument travels in d0 and a double result comes back in d0 (AAPCS64 6.4.2, 6.9): ldexp(1.5, 3) is 12.
func TestDoubleArgAndResult(t *testing.T) {
	lib := openC(t)
	ldexp := mustSym(t, lib, "ldexp")
	if _, d0, _ := CallD(ldexp, []uintptr{3}, []float64{1.5}); d0 != 12 {
		t.Fatalf("ldexp(1.5, 3) = %v", d0)
	}
}

// A structure larger than 16 bytes comes back through the address in x8 (AAPCS64 6.9 rule B.4); the Metal backend's own
// tests read one back from a message send. Here the trampoline passes x8 to a callee that ignores it: the call must not
// disturb the memory or crash.
func TestCallSKeepsResultMemory(t *testing.T) {
	lib := openC(t)
	getpid := mustSym(t, lib, "getpid")
	var res [3]uintptr
	res[0], res[1], res[2] = 1, 2, 3
	pid := CallS(getpid, uintptr(unsafe.Pointer(&res[0])))
	if int(pid) != int(Call(getpid)) || res != [3]uintptr{1, 2, 3} {
		t.Fatalf("pid %d, result memory %v", pid, res)
	}
}

// Both halves of a returned pair of doubles arrive: __sincos_stret returns the
// sine and cosine in d0 and d1.
func TestCallDReturnsBothDoubles(t *testing.T) {
	sincos := mustSym(t, openC(t), "__sincos_stret")
	if _, sin, cos := CallD(sincos, nil, []float64{0}); sin != 0 || cos != 1 {
		t.Fatalf("sincos(0) = %v, %v", sin, cos)
	}
}
