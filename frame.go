//go:build (linux && !android && (amd64 || arm64)) || (windows && arm64)

package ffi

// ffiFrame is the argument block of the assembly trampoline; offsets are fixed
// in the assembly files.
type ffiFrame struct {
	fn     uintptr
	nstack uintptr
	ret    uintptr
	fret   uint64
	ints   [8]uintptr
	flts   [8]uint64
	stack  [MaxArgs]uintptr
}

// fill loads the frame, putting nreg integer arguments in registers and the
// rest on the stack.
func (f *ffiFrame) fill(nreg int, fn uintptr, args []uintptr, floats []float32) {
	*f = ffiFrame{fn: fn}
	n := copy(f.ints[:nreg], args)
	if len(args) > n {
		f.nstack = uintptr(copy(f.stack[:], args[n:]))
	}
	for i, v := range floats {
		f.flts[i] = uint64(float32bits(v))
	}
}
