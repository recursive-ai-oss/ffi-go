# ffi

`recursiveai.org/go/internal/ffi` calls C functions in system shared libraries from Go without cgo.

It is for Recursive AI's own modules. The `internal` element of its path means that only modules under
`recursiveai.org/go/` can import it, and it exists so that they share one copy: on Linux it supplies the Go runtime's cgo
hooks, and a program cannot link two packages that do.

```go
lib, err := ffi.Open("libc.so.6")
if err != nil {
	return err
}
strlen, err := ffi.Sym(lib, "strlen")
if err != nil {
	return err
}
n := ffi.Call(strlen, uintptr(unsafe.Pointer(ffi.CString("hello"))))
```

## Platforms and Go releases

| Platform | How |
|---|---|
| Linux amd64 and arm64 | `dlopen`; the program links glibc dynamically (no musl, no `scratch` images) |
| macOS arm64 | `dlopen` through libSystem; adds `CallD` and `CallS` |
| Windows amd64 and arm64 | `LoadLibraryExW` and `syscall`; a bare DLL name loads from System32 only, and neither the current directory nor `PATH` is searched; arm64 is compiled and vetted but has not been run |
| everything else, Android and iOS included | builds; `Available` is false and `Open` returns `ErrUnsupported` |

Go 1.24, 1.25, 1.26 and 1.27. The package relies on details inside the Go runtime, listed in [RUNTIME.md](RUNTIME.md), so a
newer release counts as supported once it has been checked there.

Because two major versions could not be linked into one program, the module stays on version 1: functions are added,
never removed or changed in meaning.

## Licence

Licensed under either of the MIT licence (`LICENSE-MIT`) or the Apache License, Version 2.0 (`LICENSE-APACHE`), at your
option. Copyright Recursive AI, LLC.
