//go:build arm64 && linux
// +build arm64,linux

// cpuid_arm64.s
//
// This implementation ignores the input parameters.
// It reads the following system registers:
//   a: MIDR_EL1 (Main ID Register)
//   b: CTR_EL0 (Cache Type Register)
//   c: ID_AA64PFR0_EL1 (Processor Feature Register 0)
//   d: MPIDR_EL1 (Multiprocessor Affinity Register)
// Note: Although these registers are 64-bit, we only return their lower 32 bits.

#include "textflag.h"

// func cpuid(eax, ecx uint32) (a, b, c, d uint32)
TEXT ·cpuid(SB), NOSPLIT, $0-24
    // Read MIDR_EL1 (Main ID Register)
    // MRS Xn, MIDR_EL1 is encoded as: 0xD5300000 | (n)
    WORD $0xD5380000  // MRS X0, MIDR_EL1
    MOVW R0, a+8(FP)

    // Read CTR_EL0 (Cache Type Register)
    // MRS Xn, CTR_EL0 is encoded as: 0xD53B0020 | (n)
    WORD $0xD53B0020  // MRS X0, CTR_EL0
    MOVW R0, b+12(FP)

    // Read ID_AA64PFR0_EL1 (Processor Feature Register 0)
    // MRS Xn, ID_AA64PFR0_EL1 is encoded as: 0xD5380400 | (n)
    WORD $0xD5380400  // MRS X0, ID_AA64PFR0_EL1
    MOVW R0, c+16(FP)

    // Read MPIDR_EL1 (Multiprocessor Affinity Register)
    // MRS Xn, MPIDR_EL1 is encoded as: 0xD53800A0 | (n)
    WORD $0xD53800A5  // MRS X5, MPIDR_EL1 (using X5 to avoid clobber)
    MOVW R5, d+20(FP)

    RET
