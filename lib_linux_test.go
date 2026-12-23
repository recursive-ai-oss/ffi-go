//go:build linux && !android && (amd64 || arm64)

package ffi

const (
	cLibrary    = "libc.so.6"
	variadicPad = 0
)
