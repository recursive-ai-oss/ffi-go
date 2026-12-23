# Changelog

All notable changes to `recursiveai.org/go/internal/ffi`. Versions follow [Semantic Versioning](https://semver.org/).

## [1.0.0]

First release: C functions in system shared libraries, called from Go without cgo.

- Linux (amd64 and arm64, glibc), macOS (arm64) and Windows (amd64 and arm64). Elsewhere, Android and iOS included, it builds and `Open` returns `ErrUnsupported`.
- Go 1.24 to 1.27. [RUNTIME.md](RUNTIME.md) lists the details of the Go runtime it relies on and what the tests ran on.
- On Linux, `syscall.Setuid` and the other identity calls work in programs that import it, as they do with cgo.
