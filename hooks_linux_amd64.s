//go:build linux && !android && amd64 && !cgo

#include "textflag.h"

// Runtime hooks for a program without runtime/cgo. Every fact used here, the
// Go source that states it and the releases checked (1.24.13, 1.25.8, 1.26.8)
// are rows F1-F26 of RUNTIME.md; the comments name the row.
//
// The runtime reads these variables to find the functions it calls for thread
// creation and startup when it believes C owns the threads (F1-F6). They are
// plain data because rt0_go reads _cgo_init before any package initializer
// runs (F22).

#define ffiCreateMsgLen 27

// Runtime hooks. The runtime reads these variables to find the functions it
// calls for thread creation and startup when it believes C owns the threads.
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

// F5: the runtime's function that installs g in thread-local storage, handed to
// ffiInit at startup.
GLOBL ffiSetg<>(SB), NOPTR, $8

// F4: runtime/asm_*.s rt0_go calls _cgo_init with the C ABI as init(g0, setg_gcc, 0, 0); the g0 stack bounds
// set by rt0_go are left alone (runtime/cgo would replace the low bound with the real stack's, F4 notes).
// C ABI: void init(G *g0, void (*setg)(void*), void *, void *)
TEXT ffiInit<>(SB),NOSPLIT|NOFRAME,$0
	MOVQ SI, ffiSetg<>(SB)
	RET

TEXT ffiNop<>(SB),NOSPLIT|NOFRAME,$0
	RET

// F10: runtime/env_posix.go calls this with &[2]*byte{key, value}.
// C ABI: void setenv(char *kv[2]) keeps the C environment in step with os.Setenv.
TEXT ffiSetenv<>(SB),NOSPLIT|NOFRAME,$0
	PUSHQ BP
	MOVQ SP, BP
	MOVQ 8(DI), SI
	MOVQ 0(DI), DI
	MOVQ $1, DX
	CALL rffi_setenv(SB)
	POPQ BP
	RET

TEXT ffiUnsetenv<>(SB),NOSPLIT|NOFRAME,$0
	PUSHQ BP
	MOVQ SP, BP
	MOVQ 0(DI), DI
	CALL rffi_unsetenv(SB)
	POPQ BP
	RET

// F11: runtime/runtime_clearenv.go (Go 1.26) calls this with a nil argument.
// C ABI: void clearenv(void *)
TEXT ffiClearenv<>(SB),NOSPLIT|NOFRAME,$0
	JMP rffi_clearenv(SB)

// F6-F8: runtime/proc.go newm1 passes {g, tls, fn}; runtime/cgo gcc_linux_*.c is the model.
// C ABI: void threadStart(struct { G *g; void *tls; void (*fn)(void); } *ts)
// Starts a detached C-library thread that runs fn (the runtime's thread entry)
// with g installed, as runtime/cgo's _cgo_sys_thread_start does: all signals
// are blocked while the thread is created so that it cannot take one before the
// runtime has given it a g, and g.stack.hi carries the stack size (the runtime
// derives the low bound from the live stack pointer when stack.lo is 0).
// As there too, a creation refused with EAGAIN is tried again, up to 20 times
// with a pause one millisecond longer each time.
// Frame: attr 0, stack size 64, thread id 72, pause 80, tries 96, new mask 128,
// old mask 256.
TEXT ffiThreadStart<>(SB),NOSPLIT|NOFRAME,$0
	PUSHQ BP
	MOVQ SP, BP
	PUSHQ BX
	PUSHQ R12
	SUBQ $512, SP
	MOVQ DI, R12
	MOVQ $24, DI
	CALL rffi_malloc(SB)
	TESTQ AX, AX
	JZ nomemory
	MOVQ AX, BX
	MOVQ 0(R12), CX
	MOVQ CX, 0(BX)
	MOVQ 8(R12), CX
	MOVQ CX, 8(BX)
	MOVQ 16(R12), CX
	MOVQ CX, 16(BX)
	XORQ CX, CX
fillmask:
	MOVQ $-1, 128(SP)(CX*8)
	INCQ CX
	CMPQ CX, $16
	JLT fillmask
	MOVL $2, DI // SIG_SETMASK
	LEAQ 128(SP), SI
	LEAQ 256(SP), DX
	CALL rffi_pthread_sigmask(SB)
	LEAQ 0(SP), DI
	CALL rffi_pthread_attr_init(SB)
	LEAQ 0(SP), DI
	MOVL $1, SI // PTHREAD_CREATE_DETACHED
	CALL rffi_pthread_attr_setdetachstate(SB)
	LEAQ 0(SP), DI
	LEAQ 64(SP), SI
	CALL rffi_pthread_attr_getstacksize(SB)
	MOVQ 64(SP), CX
	MOVQ 0(BX), DX
	MOVQ CX, 8(DX)
	MOVQ $0, 96(SP)
create:
	LEAQ 72(SP), DI
	LEAQ 0(SP), SI
	LEAQ ffiThreadEntry<>(SB), DX
	MOVQ BX, CX
	CALL rffi_pthread_create(SB)
	MOVL AX, R12
	CMPL R12, $11 // EAGAIN
	JNE created
	INCQ 96(SP)
	MOVQ 96(SP), AX
	CMPQ AX, $20
	JGT created
	IMULQ $1000000, AX
	MOVQ $0, 80(SP) // tv_sec
	MOVQ AX, 88(SP) // tv_nsec
	LEAQ 80(SP), DI
	XORL SI, SI
	CALL rffi_nanosleep(SB)
	JMP create
created:
	MOVL $2, DI
	LEAQ 256(SP), SI
	XORL DX, DX
	CALL rffi_pthread_sigmask(SB)
	TESTL R12, R12
	JNZ createfailed
	ADDQ $512, SP
	POPQ R12
	POPQ BX
	POPQ BP
	RET
createfailed:
	MOVL $2, DI
	LEAQ ffiCreateMsg<>(SB), SI
	MOVQ $ffiCreateMsgLen, DX
	CALL rffi_write(SB)
	CALL rffi_abort(SB)
	RET
nomemory:
	MOVL $2, DI
	LEAQ ffiNoMemoryMsg<>(SB), SI
	MOVQ $35, DX
	CALL rffi_write(SB)
	CALL rffi_abort(SB)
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
TEXT ffiThreadEntry<>(SB),NOSPLIT|NOFRAME,$0
	PUSHQ BP
	MOVQ SP, BP
	PUSHQ BX
	PUSHQ R12
	PUSHQ R13
	PUSHQ R14
	PUSHQ R15
	SUBQ $8, SP
	MOVQ DI, BX
	MOVQ 0(BX), R12
	MOVQ 16(BX), R13
	MOVQ BX, DI
	CALL rffi_free(SB)
	MOVQ R12, DI
	MOVQ ffiSetg<>(SB), AX
	CALL AX
	CALL R13
	ADDQ $8, SP
	POPQ R15
	POPQ R14
	POPQ R13
	POPQ R12
	POPQ BX
	POPQ BP
	XORL AX, AX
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
	PUSHQ BP; \
	MOVQ SP, BP; \
	PUSHQ BX; \
	SUBQ $8, SP; \
	MOVQ DI, BX; \
	MOVQ 0(BX), AX; \
	MOVQ 0(AX), DI; \
	CALL fn(SB); \
	CMPL AX, $-1; \
	JNE done; \
	CALL rffi_errno(SB); \
	MOVL 0(AX), AX; \
done: \
	MOVLQSX AX, AX; \
	MOVQ AX, 8(BX); \
	ADDQ $8, SP; \
	POPQ BX; \
	POPQ BP; \
	RET

#define SETID2(thunk, fn) \
	TEXT thunk<>(SB),NOSPLIT|NOFRAME,$0; \
	PUSHQ BP; \
	MOVQ SP, BP; \
	PUSHQ BX; \
	SUBQ $8, SP; \
	MOVQ DI, BX; \
	MOVQ 0(BX), AX; \
	MOVQ 0(AX), DI; \
	MOVQ 8(AX), SI; \
	CALL fn(SB); \
	CMPL AX, $-1; \
	JNE done; \
	CALL rffi_errno(SB); \
	MOVL 0(AX), AX; \
done: \
	MOVLQSX AX, AX; \
	MOVQ AX, 8(BX); \
	ADDQ $8, SP; \
	POPQ BX; \
	POPQ BP; \
	RET

#define SETID3(thunk, fn) \
	TEXT thunk<>(SB),NOSPLIT|NOFRAME,$0; \
	PUSHQ BP; \
	MOVQ SP, BP; \
	PUSHQ BX; \
	SUBQ $8, SP; \
	MOVQ DI, BX; \
	MOVQ 0(BX), AX; \
	MOVQ 0(AX), DI; \
	MOVQ 8(AX), SI; \
	MOVQ 16(AX), DX; \
	CALL fn(SB); \
	CMPL AX, $-1; \
	JNE done; \
	CALL rffi_errno(SB); \
	MOVL 0(AX), AX; \
done: \
	MOVLQSX AX, AX; \
	MOVQ AX, 8(BX); \
	ADDQ $8, SP; \
	POPQ BX; \
	POPQ BP; \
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
