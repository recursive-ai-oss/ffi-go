//go:build linux && !android && arm64 && !cgo

#include "textflag.h"

// Runtime hooks for a program without runtime/cgo. Every fact used here, the
// Go source that states it and the releases checked (1.24.13, 1.25.8, 1.26.8)
// are rows F1-F26 of RUNTIME.md; the comments name the row.
//
// The runtime reads these variables to find the functions it calls for thread
// creation and startup when it believes C owns the threads (F1-F6). They are
// plain data because rt0_go reads _cgo_init before any package initializer
// runs (F22).

DATA _cgo_init+0(SB)/8, $ffiInit<>(SB)
GLOBL _cgo_init(SB), NOPTR, $8
DATA _cgo_thread_start+0(SB)/8, $ffiThreadStart<>(SB)
GLOBL _cgo_thread_start(SB), NOPTR, $8
DATA _cgo_notify_runtime_init_done+0(SB)/8, $ffiNop<>(SB)
GLOBL _cgo_notify_runtime_init_done(SB), NOPTR, $8
DATA runtime·_cgo_setenv+0(SB)/8, $ffiSetenv<>(SB)
GLOBL runtime·_cgo_setenv(SB), NOPTR, $8
DATA runtime·_cgo_unsetenv+0(SB)/8, $ffiUnsetenv<>(SB)
GLOBL runtime·_cgo_unsetenv(SB), NOPTR, $8
// Go 1.26 and later call this one from os.Clearenv; earlier releases never
// read it.
DATA runtime·_cgo_clearenv+0(SB)/8, $ffiClearenv<>(SB)
GLOBL runtime·_cgo_clearenv(SB), NOPTR, $8
GLOBL ffiKeyCreated<>(SB), NOPTR, $8
DATA _cgo_pthread_key_created+0(SB)/8, $ffiKeyCreated<>(SB)
GLOBL _cgo_pthread_key_created(SB), NOPTR, $8
GLOBL ffiSetg<>(SB), NOPTR, $8

// F4: runtime/asm_*.s rt0_go calls _cgo_init with the C ABI as init(g0, setg_gcc, 0, 0); the g0 stack bounds
// set by rt0_go are left alone (runtime/cgo would replace the low bound with the real stack's, F4 notes).
// C ABI: void init(G *g0, void (*setg)(void*), void *, void *)
TEXT ffiInit<>(SB),NOSPLIT|NOFRAME,$0
	MOVD $ffiSetg<>(SB), R2
	MOVD R1, (R2)
	RET

TEXT ffiNop<>(SB),NOSPLIT|NOFRAME,$0
	RET

// F10: runtime/env_posix.go calls this with &[2]*byte{key, value}.
// C ABI: void setenv(char *kv[2])
TEXT ffiSetenv<>(SB),NOSPLIT|NOFRAME,$0
	STP.W (R29, R30), -16(RSP)
	MOVD RSP, R29
	MOVD 8(R0), R1
	MOVD 0(R0), R0
	MOVD $1, R2
	BL rffi_setenv(SB)
	LDP.P 16(RSP), (R29, R30)
	RET

TEXT ffiUnsetenv<>(SB),NOSPLIT|NOFRAME,$0
	STP.W (R29, R30), -16(RSP)
	MOVD RSP, R29
	MOVD 0(R0), R0
	BL rffi_unsetenv(SB)
	LDP.P 16(RSP), (R29, R30)
	RET

// F11: runtime/runtime_clearenv.go (Go 1.26) calls this with a nil argument.
// C ABI: void clearenv(void *)
TEXT ffiClearenv<>(SB),NOSPLIT|NOFRAME,$0
	B rffi_clearenv(SB)

// F6-F8: runtime/proc.go newm1 passes {g, tls, fn}; runtime/cgo gcc_linux_*.c is the model.
// C ABI: void threadStart(struct { G *g; void *tls; void (*fn)(void); } *ts)
// Starts a detached C-library thread that runs fn (the runtime's thread entry)
// with g installed, as runtime/cgo's _cgo_sys_thread_start does: all signals
// are blocked while the thread is created so that it cannot take one before the
// runtime has given it a g, and g.stack.hi carries the stack size (the runtime
// derives the low bound from the live stack pointer when stack.lo is 0).
// As there too, a creation refused with EAGAIN is tried again, up to 20 times
// with a pause one millisecond longer each time.
// Frame: saved regs 16..48, attr 48, stack size 112, thread id 120,
// new mask 128, old mask 256, pause 384. R22 counts the tries.
TEXT ffiThreadStart<>(SB),NOSPLIT|NOFRAME,$0
	STP.W (R29, R30), -496(RSP)
	MOVD RSP, R29
	MOVD R19, 16(RSP)
	MOVD R20, 24(RSP)
	MOVD R21, 32(RSP)
	MOVD R22, 40(RSP)
	MOVD R0, R19
	MOVD $24, R0
	BL rffi_malloc(SB)
	CBZ R0, nomemory
	MOVD R0, R20
	MOVD 0(R19), R1
	MOVD R1, 0(R20)
	MOVD 8(R19), R1
	MOVD R1, 8(R20)
	MOVD 16(R19), R1
	MOVD R1, 16(R20)
	MOVD $-1, R1
	MOVD $0, R2
fillmask:
	ADD $128, RSP, R3
	MOVD R1, (R3)(R2<<3)
	ADD $1, R2
	CMP $16, R2
	BLT fillmask
	MOVD $2, R0 // SIG_SETMASK
	ADD $128, RSP, R1
	ADD $256, RSP, R2
	BL rffi_pthread_sigmask(SB)
	ADD $48, RSP, R0
	BL rffi_pthread_attr_init(SB)
	ADD $48, RSP, R0
	MOVD $1, R1 // PTHREAD_CREATE_DETACHED
	BL rffi_pthread_attr_setdetachstate(SB)
	ADD $48, RSP, R0
	ADD $112, RSP, R1
	BL rffi_pthread_attr_getstacksize(SB)
	MOVD 112(RSP), R1
	MOVD 0(R20), R2
	MOVD R1, 8(R2)
	MOVD $0, R22
create:
	ADD $120, RSP, R0
	ADD $48, RSP, R1
	MOVD $ffiThreadEntry<>(SB), R2
	MOVD R20, R3
	BL rffi_pthread_create(SB)
	MOVW R0, R21
	CMPW $11, R21 // EAGAIN
	BNE created
	ADD $1, R22
	CMP $20, R22
	BGT created
	MOVD $1000000, R1
	MUL R22, R1, R1
	STP (ZR, R1), 384(RSP) // tv_sec, tv_nsec
	ADD $384, RSP, R0
	MOVD $0, R1
	BL rffi_nanosleep(SB)
	B create
created:
	MOVD $2, R0
	ADD $256, RSP, R1
	MOVD $0, R2
	BL rffi_pthread_sigmask(SB)
	CBNZ R21, createfailed
	MOVD R29, RSP
	MOVD 16(RSP), R19
	MOVD 24(RSP), R20
	MOVD 32(RSP), R21
	MOVD 40(RSP), R22
	LDP.P 496(RSP), (R29, R30)
	RET
createfailed:
	MOVD $2, R0
	MOVD $ffiCreateMsg<>(SB), R1
	MOVD $27, R2
	BL rffi_write(SB)
	BL rffi_abort(SB)
	RET
nomemory:
	MOVD $2, R0
	MOVD $ffiNoMemoryMsg<>(SB), R1
	MOVD $35, R2
	BL rffi_write(SB)
	BL rffi_abort(SB)
	RET

DATA ffiCreateMsg<>+0(SB)/8, $"ffi: pth"
DATA ffiCreateMsg<>+8(SB)/8, $"read_cre"
DATA ffiCreateMsg<>+16(SB)/8, $"ate fail"
DATA ffiCreateMsg<>+24(SB)/8, $"ed\n\x00\x00\x00\x00\x00"
GLOBL ffiCreateMsg<>(SB), RODATA, $32

DATA ffiNoMemoryMsg<>+0(SB)/8, $"\x66\x66\x69\x3a\x20\x6f\x75\x74"
DATA ffiNoMemoryMsg<>+8(SB)/8, $"\x20\x6f\x66\x20\x6d\x65\x6d\x6f"
DATA ffiNoMemoryMsg<>+16(SB)/8, $"\x72\x79\x20\x69\x6e\x20\x74\x68"
DATA ffiNoMemoryMsg<>+24(SB)/8, $"\x72\x65\x61\x64\x20\x73\x74\x61"
DATA ffiNoMemoryMsg<>+32(SB)/8, $"\x72\x74\x0a\x00\x00\x00\x00\x00"
GLOBL ffiNoMemoryMsg<>(SB), RODATA, $40

// F9: the model is runtime/cgo threadentry and crosscall1 (gcc_amd64.S, gcc_arm64.S).
// C ABI: void *threadEntry(void *ts)
// The runtime's thread entry and setg are Go code that uses every register,
// so x19-x28 and the low halves of v8-v15, which the C ABI makes callee-saved,
// are saved here and restored when the entry returns (as runtime/cgo's
// crosscall1 does) because the C library continues after the thread function
// returns.
TEXT ffiThreadEntry<>(SB),NOSPLIT|NOFRAME,$0
	STP.W (R29, R30), -160(RSP)
	MOVD RSP, R29
	STP (R19, R20), 16(RSP)
	STP (R21, R22), 32(RSP)
	STP (R23, R24), 48(RSP)
	STP (R25, R26), 64(RSP)
	STP (R27, g), 80(RSP)
	FSTPD (F8, F9), 96(RSP)
	FSTPD (F10, F11), 112(RSP)
	FSTPD (F12, F13), 128(RSP)
	FSTPD (F14, F15), 144(RSP)
	MOVD R0, R19
	MOVD 0(R19), R20
	MOVD 16(R19), R21
	MOVD R19, R0
	BL rffi_free(SB)
	MOVD R20, R0
	MOVD $ffiSetg<>(SB), R1
	MOVD (R1), R1
	BL (R1)
	BL (R21)
	// RSP is where it was before the calls. R29 need not be: a signal taken while
	// Go code ran on this stack can have overwritten a saved copy of it (F28), so
	// nothing here takes the stack pointer from it.
	FLDPD 96(RSP), (F8, F9)
	FLDPD 112(RSP), (F10, F11)
	FLDPD 128(RSP), (F12, F13)
	FLDPD 144(RSP), (F14, F15)
	LDP 16(RSP), (R19, R20)
	LDP 32(RSP), (R21, R22)
	LDP 48(RSP), (R23, R24)
	LDP 64(RSP), (R25, R26)
	LDP 80(RSP), (R27, g)
	LDP.P 160(RSP), (R29, R30)
	MOVD $0, R0
	RET

// The set*id functions, the model being runtime/cgo linux_syscall.c.
// C ABI: void fn(struct { uintptr *args; uintptr retval; } *x)
// retval is what the C library returned, a C int, or errno if that was -1
// (__errno_location gives the calling thread's).
DATA syscall·cgo_libc_setegid+0(SB)/8, $ffiSetegid<>(SB)
GLOBL syscall·cgo_libc_setegid(SB), NOPTR, $8
DATA syscall·cgo_libc_seteuid+0(SB)/8, $ffiSeteuid<>(SB)
GLOBL syscall·cgo_libc_seteuid(SB), NOPTR, $8
DATA syscall·cgo_libc_setgid+0(SB)/8, $ffiSetgid<>(SB)
GLOBL syscall·cgo_libc_setgid(SB), NOPTR, $8
DATA syscall·cgo_libc_setgroups+0(SB)/8, $ffiSetgroups<>(SB)
GLOBL syscall·cgo_libc_setgroups(SB), NOPTR, $8
DATA syscall·cgo_libc_setregid+0(SB)/8, $ffiSetregid<>(SB)
GLOBL syscall·cgo_libc_setregid(SB), NOPTR, $8
DATA syscall·cgo_libc_setresgid+0(SB)/8, $ffiSetresgid<>(SB)
GLOBL syscall·cgo_libc_setresgid(SB), NOPTR, $8
DATA syscall·cgo_libc_setresuid+0(SB)/8, $ffiSetresuid<>(SB)
GLOBL syscall·cgo_libc_setresuid(SB), NOPTR, $8
DATA syscall·cgo_libc_setreuid+0(SB)/8, $ffiSetreuid<>(SB)
GLOBL syscall·cgo_libc_setreuid(SB), NOPTR, $8
DATA syscall·cgo_libc_setuid+0(SB)/8, $ffiSetuid<>(SB)
GLOBL syscall·cgo_libc_setuid(SB), NOPTR, $8

#define SETID1(thunk, fn) \
	TEXT thunk<>(SB),NOSPLIT|NOFRAME,$0; \
	STP.W (R29, R30), -32(RSP); \
	MOVD RSP, R29; \
	MOVD R19, 16(RSP); \
	MOVD R0, R19; \
	MOVD 0(R19), R9; \
	MOVD 0(R9), R0; \
	BL fn(SB); \
	CMNW $1, R0; \
	BNE done; \
	BL rffi_errno(SB); \
	MOVW (R0), R0; \
done: \
	SXTW R0, R0; \
	MOVD R0, 8(R19); \
	MOVD 16(RSP), R19; \
	LDP.P 32(RSP), (R29, R30); \
	RET

#define SETID2(thunk, fn) \
	TEXT thunk<>(SB),NOSPLIT|NOFRAME,$0; \
	STP.W (R29, R30), -32(RSP); \
	MOVD RSP, R29; \
	MOVD R19, 16(RSP); \
	MOVD R0, R19; \
	MOVD 0(R19), R9; \
	MOVD 0(R9), R0; \
	MOVD 8(R9), R1; \
	BL fn(SB); \
	CMNW $1, R0; \
	BNE done; \
	BL rffi_errno(SB); \
	MOVW (R0), R0; \
done: \
	SXTW R0, R0; \
	MOVD R0, 8(R19); \
	MOVD 16(RSP), R19; \
	LDP.P 32(RSP), (R29, R30); \
	RET

#define SETID3(thunk, fn) \
	TEXT thunk<>(SB),NOSPLIT|NOFRAME,$0; \
	STP.W (R29, R30), -32(RSP); \
	MOVD RSP, R29; \
	MOVD R19, 16(RSP); \
	MOVD R0, R19; \
	MOVD 0(R19), R9; \
	MOVD 0(R9), R0; \
	MOVD 8(R9), R1; \
	MOVD 16(R9), R2; \
	BL fn(SB); \
	CMNW $1, R0; \
	BNE done; \
	BL rffi_errno(SB); \
	MOVW (R0), R0; \
done: \
	SXTW R0, R0; \
	MOVD R0, 8(R19); \
	MOVD 16(RSP), R19; \
	LDP.P 32(RSP), (R29, R30); \
	RET

SETID1(ffiSetegid, rffi_setegid)
SETID1(ffiSeteuid, rffi_seteuid)
SETID1(ffiSetgid, rffi_setgid)
SETID2(ffiSetgroups, rffi_setgroups)
SETID2(ffiSetregid, rffi_setregid)
SETID3(ffiSetresgid, rffi_setresgid)
SETID3(ffiSetresuid, rffi_setresuid)
SETID2(ffiSetreuid, rffi_setreuid)
SETID1(ffiSetuid, rffi_setuid)
