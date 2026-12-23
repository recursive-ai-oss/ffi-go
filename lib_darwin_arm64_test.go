//go:build !ios

package ffi

const (
	cLibrary    = "/usr/lib/libSystem.B.dylib"
	variadicPad = 5
)
