// Package ffiprobe holds a thread entry written only for the tests of
// ffi: it runs on a thread that the runtime hook created and records
// what the new thread looked like at its first instruction. Nothing imports it
// outside those tests.
package ffiprobe
