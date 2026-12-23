//go:build !android

#include "textflag.h"

TEXT ffiDlopenThunk<>(SB),NOSPLIT|NOFRAME,$0
	B rffi_dlopen(SB)
TEXT ffiDlsymThunk<>(SB),NOSPLIT|NOFRAME,$0
	B rffi_dlsym(SB)
TEXT ffiDlerrorThunk<>(SB),NOSPLIT|NOFRAME,$0
	B rffi_dlerror(SB)

TEXT ·ffiDlopenAddr(SB),NOSPLIT,$0-8
	MOVD $ffiDlopenThunk<>(SB), R0
	MOVD R0, ret+0(FP)
	RET
TEXT ·ffiDlsymAddr(SB),NOSPLIT,$0-8
	MOVD $ffiDlsymThunk<>(SB), R0
	MOVD R0, ret+0(FP)
	RET
TEXT ·ffiDlerrorAddr(SB),NOSPLIT,$0-8
	MOVD $ffiDlerrorThunk<>(SB), R0
	MOVD R0, ret+0(FP)
	RET
