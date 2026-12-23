//go:build linux && !android && (amd64 || arm64)

package ffiprobe

// Available reports whether the probe exists for this platform.
const Available = true

//go:cgo_import_dynamic libc_pthread_self pthread_self "libpthread.so.0"
//go:cgo_import_dynamic _ _ "libpthread.so.0"

// Mask is the signal mask the probe thread started with (kernel layout:
// bit n-1 is signal n). Tid is its pthread_t. Both are valid once Started is 1.
// The thread keeps running until Release is set to 1, so a test can inspect it
// while it is alive.
var (
	Mask    uint64
	Tid     uintptr
	Started uint32
	Release uint32
)

// HookAddr is the address of the thread-start function the runtime calls
// (the value of its _cgo_thread_start variable).
func HookAddr() uintptr

// EntryAddr is the address of the probe thread function, to be put in the fn
// field of the thread-start record.
func EntryAddr() uintptr
