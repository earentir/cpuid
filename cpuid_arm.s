//go:build arm && linux
// +build arm,linux

// cpuid_arm.s
//
// This implementation ignores the input parameters.
// It reads the following CP15 registers:
//   a: Main ID Register (MIDR)
//   b: Cache Type Register (CTR)
//   c: Processor Feature Register 0 (PFR0)
//   d: Multiprocessor Affinity Register (MPIDR)

#include "textflag.h"

// func cpuid(eax, ecx uint32) (a, b, c, d uint32)
TEXT ·cpuid(SB), NOSPLIT, $0-24
    // Read MIDR (Main ID Register)
    // MRC p15, 0, r0, c0, c0, 0 encoded as WORD
    WORD $0xEE100F10  // MRC p15, 0, r0, c0, c0, 0
    MOVW R0, a+8(FP)

    // Read CTR (Cache Type Register)
    // MRC p15, 0, r0, c0, c0, 1 encoded as WORD
    WORD $0xEE100F30  // MRC p15, 0, r0, c0, c0, 1
    MOVW R0, b+12(FP)

    // Read PFR0 (Processor Feature Register 0)
    // MRC p15, 0, r0, c0, c1, 0 encoded as WORD
    WORD $0xEE100F50  // MRC p15, 0, r0, c0, c1, 0
    MOVW R0, c+16(FP)

    // Read MPIDR (Multiprocessor Affinity Register)
    // MRC p15, 0, r0, c0, c0, 5 encoded as WORD
    WORD $0xEE100FB0  // MRC p15, 0, r0, c0, c0, 5
    MOVW R0, d+20(FP)

    RET
