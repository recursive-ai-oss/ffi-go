//go:build !android

#include "textflag.h"

// F15: runtime.cgocall runs this on the system stack, 16-byte aligned, with the frame address in the first argument register.
// C ABI: void tramp(ffiFrame *f)
// Frame offsets: fn 0, nstack 8, ret 16, fret 24, ints 32, flts 96, stack 160.
TEXT ffiTramp<>(SB),NOSPLIT|NOFRAME,$0
	PUSHQ BP
	MOVQ SP, BP
	PUSHQ BX
	SUBQ $8, SP
	MOVQ DI, BX
	MOVQ 8(BX), CX
	MOVQ CX, AX
	ADDQ $1, AX
	ANDQ $~1, AX
	SHLQ $3, AX
	SUBQ AX, SP
	XORQ R8, R8
copy:
	CMPQ R8, CX
	JGE copied
	MOVQ 160(BX)(R8*8), AX
	MOVQ AX, 0(SP)(R8*8)
	INCQ R8
	JMP copy
copied:
	MOVSD 96(BX), X0
	MOVSD 104(BX), X1
	MOVSD 112(BX), X2
	MOVSD 120(BX), X3
	MOVSD 128(BX), X4
	MOVSD 136(BX), X5
	MOVSD 144(BX), X6
	MOVSD 152(BX), X7
	MOVQ 32(BX), DI
	MOVQ 40(BX), SI
	MOVQ 48(BX), DX
	MOVQ 56(BX), CX
	MOVQ 64(BX), R8
	MOVQ 72(BX), R9
	MOVQ 0(BX), R10
	MOVL $8, AX
	CALL R10
	MOVQ AX, 16(BX)
	MOVSD X0, 24(BX)
	LEAQ -8(BP), SP
	POPQ BX
	POPQ BP
	RET

TEXT ffiDlopenThunk<>(SB),NOSPLIT|NOFRAME,$0
	JMP rffi_dlopen(SB)
TEXT ffiDlsymThunk<>(SB),NOSPLIT|NOFRAME,$0
	JMP rffi_dlsym(SB)
TEXT ffiDlerrorThunk<>(SB),NOSPLIT|NOFRAME,$0
	JMP rffi_dlerror(SB)

TEXT ·ffiTrampAddr(SB),NOSPLIT,$0-8
	LEAQ ffiTramp<>(SB), AX
	MOVQ AX, ret+0(FP)
	RET
TEXT ·ffiDlopenAddr(SB),NOSPLIT,$0-8
	LEAQ ffiDlopenThunk<>(SB), AX
	MOVQ AX, ret+0(FP)
	RET
TEXT ·ffiDlsymAddr(SB),NOSPLIT,$0-8
	LEAQ ffiDlsymThunk<>(SB), AX
	MOVQ AX, ret+0(FP)
	RET
TEXT ·ffiDlerrorAddr(SB),NOSPLIT,$0-8
	LEAQ ffiDlerrorThunk<>(SB), AX
	MOVQ AX, ret+0(FP)
	RET
