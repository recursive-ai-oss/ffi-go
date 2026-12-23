//go:build !android

#include "textflag.h"

// Thread function started by the runtime's thread-start hook: reads the signal
// mask, notes pthread_self, announces itself and waits to be released.
TEXT probeEntry<>(SB),NOSPLIT|NOFRAME,$0
	PUSHQ BP
	MOVQ SP, BP
	MOVQ $14, AX // rt_sigprocmask(SIG_BLOCK, NULL, &Mask, 8)
	XORQ DI, DI
	XORQ SI, SI
	LEAQ ·Mask(SB), DX
	MOVQ $8, R10
	SYSCALL
	CALL libc_pthread_self(SB)
	// Use every register the C ABI makes callee-saved, as Go code does; the
	// thread entry must put them back.
	MOVQ $0x1111, BX
	MOVQ $0x1212, R12
	MOVQ $0x1313, R13
	MOVQ $0x1414, R14
	MOVQ $0x1515, R15
	MOVQ AX, ·Tid(SB)
	MOVL $1, AX
	XCHGL AX, ·Started(SB)
spin:
	MOVL ·Release(SB), AX
	TESTL AX, AX
	JNZ done
	MOVQ $24, AX // sched_yield
	SYSCALL
	JMP spin
done:
	POPQ BP
	RET

TEXT ·HookAddr(SB),NOSPLIT,$0-8
	MOVQ _cgo_thread_start(SB), AX
	MOVQ AX, ret+0(FP)
	RET

TEXT ·EntryAddr(SB),NOSPLIT,$0-8
	LEAQ probeEntry<>(SB), AX
	MOVQ AX, ret+0(FP)
	RET
