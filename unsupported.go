//go:build !((linux && !android && (amd64 || arm64)) || (windows && (amd64 || arm64)) || (darwin && !ios && arm64))

package ffi

// Available reports whether this platform can call C functions.
const Available = false

// Open always fails with [ErrUnsupported] on this platform.
func Open(names ...string) (uintptr, error) { return 0, ErrUnsupported }

// Sym always fails with [ErrUnsupported] on this platform.
func Sym(lib uintptr, name string) (uintptr, error) { return 0, ErrUnsupported }

func callRaw(uintptr, []uintptr, []float32) uintptr { panic(ErrUnsupported) }
