// Command cgolinkprog is built by the tests with cgo enabled: it links the
// standard library's runtime/cgo (through os/user's C lookup) next to ffi.
package main

import (
	"fmt"
	"os"
	"os/user"
	"unsafe"

	"recursiveai.org/go/internal/ffi"
)

func main() {
	_, err := user.Current()
	fmt.Println("user:", err)
	lib, err := ffi.Open("libc.so.6")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	strlen, err := ffi.Sym(lib, "strlen")
	if err != nil || ffi.Call(strlen, uintptr(unsafe.Pointer(ffi.CString("cgo")))) != 3 {
		fmt.Println("strlen:", err)
		os.Exit(1)
	}
}
