//go:build linux && !android && (amd64 || arm64)

package ffi

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"

	"recursiveai.org/go/internal/ffi/internal/ffiprobe"
)

// Every Go thread that enters C must have valid C thread-local state, which is
// what the runtime hooks provide; pthread_self differs per thread.
func TestManyThreads(t *testing.T) {
	lib, _ := Open("libc.so.6")
	self, _ := Sym(lib, "pthread_self")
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

// The runtime's thread-start contract (runtime/cgo gcc_linux_*.c): the new
// thread is created detached and with every signal blocked, so that it cannot
// take a signal before the runtime has given it a g. The hook is called with a
// thread-start record {g, tls, fn} exactly as the runtime does; fn is a probe.
func TestThreadStartHook(t *testing.T) {
	if !ffiprobe.Available {
		t.Skip("probe exists for linux/amd64 and linux/arm64 only")
	}
	lib, err := Open("libc.so.6")
	if err != nil {
		t.Fatal(err)
	}
	getattr := mustSym(t, lib, "pthread_getattr_np")
	getdetach := mustSym(t, lib, "pthread_attr_getdetachstate")
	destroy := mustSym(t, lib, "pthread_attr_destroy")
	g := new([4]uintptr) // stands in for the runtime's g: the hook stores the stack size at +8
	ts := [3]uintptr{uintptr(unsafe.Pointer(g)), 0, ffiprobe.EntryAddr()}
	Call(ffiprobe.HookAddr(), uintptr(unsafe.Pointer(&ts)))
	for i := 0; atomic.LoadUint32(&ffiprobe.Started) == 0; i++ {
		if i > 5000 {
			t.Fatal("thread did not start")
		}
		time.Sleep(time.Millisecond)
	}
	defer atomic.StoreUint32(&ffiprobe.Release, 1)
	if g[1] < 64<<10 {
		t.Errorf("stack size left in g.stack.hi = %d, want the pthread default", g[1])
	}
	// SIGUSR1 (10), SIGURG (23) and SIGPROF (27) are the signals a Go program
	// receives; kernel bit n-1 for signal n.
	for _, sig := range []uint{10, 23, 27} {
		if ffiprobe.Mask&(1<<(sig-1)) == 0 {
			t.Errorf("signal %d not blocked in the new thread (mask %#x)", sig, ffiprobe.Mask)
		}
	}
	// PTHREAD_CREATE_DETACHED is 1; a joinable thread would leak its stack.
	var attr [128]byte
	if r := Call(getattr, ffiprobe.Tid, uintptr(unsafe.Pointer(&attr[0]))); r != 0 {
		t.Fatalf("pthread_getattr_np = %d", r)
	}
	var state int32 = -1
	Call(getdetach, uintptr(unsafe.Pointer(&attr[0])), uintptr(unsafe.Pointer(&state)))
	Call(destroy, uintptr(unsafe.Pointer(&attr[0])))
	if state != 1 {
		t.Errorf("detach state = %d, want detached (1)", state)
	}
}

// runtime/env_posix.go and runtime_clearenv.go: with the cgo flag set the
// runtime forwards os.Setenv, os.Unsetenv and (Go 1.26+) os.Clearenv to the C
// library, so drivers read the environment the Go program set.
func TestEnvironmentReachesC(t *testing.T) {
	lib, err := Open("libc.so.6")
	if err != nil {
		t.Fatal(err)
	}
	getenv := mustSym(t, lib, "getenv")
	read := func(name string) string {
		n := CString(name)
		defer runtime.KeepAlive(n)
		return GoString(Call(getenv, uintptr(unsafe.Pointer(n))), 256)
	}
	t.Setenv("FFI_TEST_VALUE", "hello")
	if got := read("FFI_TEST_VALUE"); got != "hello" {
		t.Errorf("getenv after Setenv = %q", got)
	}
	os.Unsetenv("FFI_TEST_VALUE")
	if got := read("FFI_TEST_VALUE"); got != "" {
		t.Errorf("getenv after Unsetenv = %q", got)
	}
	if !runtimeClearsCEnv() {
		t.Skip("this Go release does not forward os.Clearenv to C")
	}
	saved := os.Environ()
	defer func() {
		for _, kv := range saved {
			k, v, _ := strings.Cut(kv, "=")
			os.Setenv(k, v)
		}
	}()
	os.Setenv("FFI_TEST_VALUE", "again")
	os.Clearenv()
	if got := read("FFI_TEST_VALUE"); got != "" {
		t.Errorf("getenv after Clearenv = %q", got)
	}
}

// runtimeClearsCEnv: os.Clearenv reaches C from Go 1.26.
func runtimeClearsCEnv() bool {
	v := runtime.Version()
	var minor int
	if _, err := fmt.Sscanf(v, "go1.%d", &minor); err != nil {
		return true
	}
	return minor >= 26
}

// Open takes a full path, keeps the library's symbols to itself and reports the
// loader's own message.
func TestOpenPath(t *testing.T) {
	openC(t)
	maps, err := os.ReadFile("/proc/self/maps")
	if err != nil {
		t.Fatal(err)
	}
	var path string
	for _, f := range strings.Fields(string(maps)) {
		if strings.HasPrefix(f, "/") && strings.Contains(f, "libc") {
			path = f
		}
	}
	if _, err := Open(path); err != nil {
		t.Fatalf("Open(%q): %v", path, err)
	}
	_, err = Open("/no/such/library.so")
	if err == nil || !strings.Contains(err.Error(), "/no/such/library.so") {
		t.Fatalf("error without the loader's message: %v", err)
	}
}
