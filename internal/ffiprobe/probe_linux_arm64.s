//go:build !android

#include "textflag.h"

// Thread function started by the runtime's thread-start hook: reads the signal
// mask, notes pthread_self, announces itself and waits to be released.
TEXT probeEntry<>(SB),NOSPLIT|NOFRAME,$0
	STP.W (R29, R30), -16(RSP)
	MOVD RSP, R29
	MOVD $135, R8 // rt_sigprocmask(SIG_BLOCK, NULL, &Mask, 8)
	MOVD $0, R0
	MOVD $0, R1
	MOVD $·Mask(SB), R2
	MOVD $8, R3
	SVC
	BL libc_pthread_self(SB)
	MOVD $·Tid(SB), R1
	MOVD R0, (R1)
	// Use every register the C ABI makes callee-saved, as Go code does; the
	// thread entry must put them back.
	MOVD $0x2222, R19
	MOVD $0x2323, R20
	MOVD $0x2424, R21
	MOVD $0x2525, R22
	MOVD $0x2626, R23
	MOVD $0x2727, R24
	MOVD $0x2828, R25
	MOVD $0x2929, R26
	MOVD $0x3030, R27
	MOVD $0x3131, g
	FMOVD $1.5, F8
	FMOVD $1.5, F9
	FMOVD $1.5, F10
	FMOVD $1.5, F11
	FMOVD $1.5, F12
	FMOVD $1.5, F13
	FMOVD $1.5, F14
	FMOVD $1.5, F15
	MOVD $·Started(SB), R1
	MOVW $1, R2
	MOVW R2, (R1)
spin:
	MOVD $·Release(SB), R1
	MOVWU (R1), R2
	CBNZ R2, done
	MOVD $124, R8 // sched_yield
	SVC
	B spin
done:
	LDP.P 16(RSP), (R29, R30)
	RET

TEXT ·HookAddr(SB),NOSPLIT,$0-8
	MOVD _cgo_thread_start(SB), R0
	MOVD R0, ret+0(FP)
	RET

TEXT ·EntryAddr(SB),NOSPLIT,$0-8
	MOVD $probeEntry<>(SB), R0
	MOVD R0, ret+0(FP)
	RET
