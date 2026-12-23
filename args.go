//go:build (linux && !android && (amd64 || arm64)) || (windows && (amd64 || arm64)) || (darwin && !ios && arm64)

package ffi

import (
	"math"
	"strings"
)

func float32bits(f float32) uintptr { return uintptr(math.Float32bits(f)) }

// validName reports whether s can be handed to the loader as it stands: an
// empty name means the program itself to dlopen, and a NUL byte would cut the
// name short.
func validName(s string) bool { return s != "" && strings.IndexByte(s, 0) < 0 }
