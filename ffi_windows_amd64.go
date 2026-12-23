package ffi

import "syscall"

func callRaw(fn uintptr, args []uintptr, floats []float32) uintptr {
	if len(floats) == 0 {
		r, _, _ := syscall.SyscallN(fn, args...)
		return r
	}
	// Registers are assigned by position on Windows x64 and the standard
	// library loads each of the first four slots into both the integer and the
	// floating-point register, so a float32 at position i is its bits in slot i.
	var a [MaxArgs + maxFloats]uintptr
	n := copy(a[:], args)
	for _, v := range floats {
		a[n] = float32bits(v)
		n++
	}
	r, _, _ := syscall.SyscallN(fn, a[:n]...)
	return r
}
