//go:build !android && (amd64 || arm64)

package ffi

import (
	"os"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"recursiveai.org/go/internal/ffi/internal/ffiprobe"
)

// pthread_create answers EAGAIN while the system is out of threads, which the
// thread-start hook waits out as runtime/cgo does instead of aborting. Here the
// user's process limit refuses the thread for the first 40 ms.
func TestThreadStartRetries(t *testing.T) {
	if !ffiprobe.Available {
		t.Skip("probe exists for linux/amd64 and linux/arm64 only")
	}
	if os.Getuid() == 0 {
		t.Skip("the process limit does not bind root")
	}
	const rlimitNPROC = 6
	var old syscall.Rlimit
	if err := syscall.Getrlimit(rlimitNPROC, &old); err != nil {
		t.Fatal(err)
	}
	atomic.StoreUint32(&ffiprobe.Started, 0)
	atomic.StoreUint32(&ffiprobe.Release, 1)
	g := new([4]uintptr)
	ts := [3]uintptr{uintptr(unsafe.Pointer(g)), 0, ffiprobe.EntryAddr()}
	low := syscall.Rlimit{Cur: 1, Max: old.Max}
	if err := syscall.Setrlimit(rlimitNPROC, &low); err != nil {
		t.Fatal(err)
	}
	restore := func() { syscall.Setrlimit(rlimitNPROC, &old) }
	defer restore()
	timer := time.AfterFunc(40*time.Millisecond, restore)
	defer timer.Stop()
	start := time.Now()
	Call(ffiprobe.HookAddr(), uintptr(unsafe.Pointer(&ts)))
	if waited := time.Since(start); waited < 30*time.Millisecond {
		t.Errorf("the hook returned after %v: the thread was not refused", waited)
	}
	for i := 0; atomic.LoadUint32(&ffiprobe.Started) == 0; i++ {
		if i > 5000 {
			t.Fatal("thread did not start")
		}
		time.Sleep(time.Millisecond)
	}
}
