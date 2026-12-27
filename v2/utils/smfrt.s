#include "go_asm.h"
#include "textflag.h"

// Generic SMF real-time service caller.
//
// func SmfrtCallX(parmlist *SmfrtParmlist, offset uintptr, dsa unsafe.Pointer) (rc, rsn uintptr)
//
// R1 points to the three-address parameter list. R13 is set to a per-call
// 31-bit DSA while the service runs, and the Go g, R14, and R15 values are
// saved in that DSA. The AMODE 64 service entry points are located through
// CVT -> SMCA -> vector table -> entry point descriptor, matching the
// documented control-block call method and the HLL manual examples.
TEXT ·SmfrtCallX(SB), NOSPLIT|NOFRAME, $0
	MOVD parmlist+0(FP), R1
	MOVD offset+8(FP), R2
	MOVD dsa+16(FP), R7
	MOVD g, 192(R7)
	MOVD R14, 200(R7)
	MOVD R15, 208(R7)
	MOVD R7, g

	// LLGT R3,16(0,0)      CVT pointer from PSA+16
	BYTE $0xE3; BYTE $0x30; BYTE $0x00; BYTE $0x10; BYTE $0x00; BYTE $0x17
	// LLGT R3,196(R3)      SMCA pointer from CVT+196
	BYTE $0xE3; BYTE $0x33; BYTE $0x00; BYTE $0xC4; BYTE $0x00; BYTE $0x17
	CMPBEQ R3, $0, smfrtCallMissing
	// L R3,376(R3)         SMCA real-time vector table pointer
	BYTE $0x58; BYTE $0x33; BYTE $0x01; BYTE $0x78
	// LLGT R3,180(R3)      entry point descriptor pointer
	BYTE $0xE3; BYTE $0x33; BYTE $0x00; BYTE $0xB4; BYTE $0x00; BYTE $0x17
	ADD R2, R3
	// LLGT R15,0(R3)       service entry point address
	BYTE $0xE3; BYTE $0xF3; BYTE $0x00; BYTE $0x00; BYTE $0x00; BYTE $0x17
	// BALR R14,R15         call the AMODE 64 service
	BYTE $0x05; BYTE $0xEF

	MOVD 208(g), R15
	MOVD 200(g), R14
	MOVD 192(g), R7
	MOVD R7, g
	MOVD $0, rc+24(FP)
	MOVD $0, rsn+32(FP)
	RET

smfrtCallMissing:
	MOVD 208(g), R15
	MOVD 200(g), R14
	MOVD 192(g), R7
	MOVD R7, g
	MOVD $12, rc+24(FP)
	MOVD $0x0C02, rsn+32(FP)
	RET
