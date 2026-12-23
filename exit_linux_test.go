//go:build !android && (amd64 || arm64)

package ffi

import (
	"os"
	"runtime"
	"strconv"
	"sync"
	"syscall"
	"testing"
	"time"
)

// A goroutine that ends while locked to its thread ends the thread: the Go code
// returns to the thread function the hook gave the C library, which must hand
// the registers back as it got them for the C library to finish the thread.
func TestThreadsExit(t *testing.T) {
	self := mustSym(t, openC(t), "pthread_self")
	for range 20 {
		var wg sync.WaitGroup
		tids := make(chan int, 16)
		for range 16 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				runtime.LockOSThread() // and never unlock
				Call(self)
				tids <- syscall.Gettid()
			}()
		}
		wg.Wait()
		close(tids)
		deadline := time.Now().Add(10 * time.Second)
		for tid := range tids {
			// The process's first thread is parked rather than ended.
			for tid != os.Getpid() {
				if _, err := os.Stat("/proc/self/task/" + strconv.Itoa(tid)); err != nil {
					break
				}
				if time.Now().After(deadline) {
					t.Fatalf("thread %d is still there", tid)
				}
				time.Sleep(time.Millisecond)
			}
		}
		runtime.GC()
	}
}
