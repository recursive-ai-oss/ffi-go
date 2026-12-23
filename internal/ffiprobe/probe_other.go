//go:build !(linux && !android && (amd64 || arm64))

package ffiprobe

// Available reports whether the probe exists for this platform.
const Available = false

var (
	Mask    uint64
	Tid     uintptr
	Started uint32
	Release uint32
)

// HookAddr is not available on this platform.
func HookAddr() uintptr { return 0 }

// EntryAddr is not available on this platform.
func EntryAddr() uintptr { return 0 }
