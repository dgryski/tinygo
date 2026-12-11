// Translated from the Renesas FSP SCE5 procedures by c2go.py in
// github.com/dgryski/tiny/espaes/sce5/gen, keeping only what GetRNG uses.
// Source: ra/fsp/src/r_sce/crypto_procedures/src/sce5/plainkey/primitive
// Copyright (c) 2020 - 2026 Renesas Electronics Corporation and/or its affiliates
// SPDX-License-Identifier: BSD-3-Clause

//go:build ra4m1

package machine

import "math/bits"

// HW_SCE_func001 (hw_sce_func001.c)
func sceFunc001(ARG1, ARG2, ARG3, ARG4 uint32) {
	sceReg(0xA4).Set(0x400f388d)
	for 1 != sceBit(0x104, 31) {
	}
	sceReg(0x100).Set(bits.ReverseBytes32(ARG1))
	sceReg(0x100).Set(bits.ReverseBytes32(ARG2))
	sceReg(0x100).Set(bits.ReverseBytes32(ARG3))
	sceReg(0x100).Set(bits.ReverseBytes32(ARG4))
	for 0 != sceBit(0xA8, 16) {
	}
}

// HW_SCE_func002 (hw_sce_func002.c)
func sceFunc002(ARG1, ARG2, ARG3, ARG4 uint32) {
	sceReg(0xA4).Set(0x400e388d)
	for 1 != sceBit(0x104, 31) {
	}
	sceReg(0x100).Set(bits.ReverseBytes32(ARG1))
	sceReg(0x100).Set(bits.ReverseBytes32(ARG2))
	sceReg(0x100).Set(bits.ReverseBytes32(ARG3))
	sceReg(0x100).Set(bits.ReverseBytes32(ARG4))
	for 0 != sceBit(0xA8, 17) {
	}
}

// HW_SCE_func003 (hw_sce_func003.c)
func sceFunc003(ARG1, ARG2, ARG3, ARG4 uint32) {
	sceReg(0xA4).Set(0x400d388d)
	for 1 != sceBit(0x104, 31) {
	}
	sceReg(0x100).Set(bits.ReverseBytes32(ARG1))
	sceReg(0x100).Set(bits.ReverseBytes32(ARG2))
	sceReg(0x100).Set(bits.ReverseBytes32(ARG3))
	sceReg(0x100).Set(bits.ReverseBytes32(ARG4))
}

// HW_SCE_SoftwareResetSub (hw_sce_p00.c)
func sceSoftwareResetSub() {
	sceReg(0x138).Set(0x00000000)
	sceReg(0x1D0).Set(0x00000000)
	sceReg(0x1D0).Set(0x00000000)
}

// HW_SCE_SelfCheck1SubSub (hw_sce_subprc01.c)
func sceSelfCheck1SubSub() {
	sceReg(0x138).Set(0xf597806A)
	sceReg(0x10C).Set(0x00010001)
	sceReg(0x80).Set(0x00000001)
	sceReg(0xA4).Set(0x00000008)
	sceReg(0x8C).Set(0x00000100)
	for 0 != sceBit(0x64, 11) {
	}
	sceReg(0x64).Set(0x00000008)
	sceReg(0x7C).Set(0x00000001)
	sceReg(0x14).Set(0x10103005)
	sceReg(0x10).Set(0x01234567)
	sceReg(0x14).Set(0x10103015)
	sceReg(0x1D0).Set(0x00000000)
	sceReg(0x1D0).Set(0x00000000)
	for 0 != sceBit(0x00, 31) {
	}
	sceReg(0x138).Set(0xf597806A)
	sceReg(0xF0).Set(0x00000000)
	sceReg(0x10C).Set(0x00010001)
	sceReg(0x80).Set(0x00000001)
	sceReg(0xA4).Set(0x00000008)
	sceReg(0x8C).Set(0x00000102)
	for 0 != sceBit(0x64, 11) {
	}
	sceReg(0x64).Set(0x00000008)
	sceReg(0x7C).Set(0x00000001)
	sceReg(0x14).Set(0x10303005)
	sceReg(0x10).Set(0xefa59826)
	sceReg(0x14).Set(0x10303015)
	sceReg(0x1D0).Set(0x00000000)
	sceReg(0x1D0).Set(0x00000000)
	for 0 != sceBit(0x00, 31) {
	}
	sceReg(0x138).Set(0xf597806A)
	sceReg(0xF0).Set(0x00000000)
	sceReg(0x10C).Set(0x00010001)
	sceReg(0x80).Set(0x00000001)
	sceReg(0xA4).Set(0x00000008)
	for 0 != sceBit(0x64, 11) {
	}
	sceReg(0x64).Set(0x00000008)
	sceReg(0x8C).Set(0x00000100)
	sceReg(0x7C).Set(0x00000001)
	sceReg(0x78).Set(0x00000001)
	sceReg(0x14).Set(0x10303005)
	sceReg(0x10).Set(0x6159465e)
	sceReg(0x14).Set(0x10303015)
	sceReg(0x1D0).Set(0x00000000)
	sceReg(0x1D0).Set(0x00000000)
	for 0 != sceBit(0x00, 31) {
	}
	sceReg(0x138).Set(0xf597806A)
	sceReg(0xF0).Set(0x00000000)
	sceReg(0x10C).Set(0x00010001)
	sceReg(0x80).Set(0x00000001)
	sceReg(0xA4).Set(0x00000008)
	sceReg(0x8C).Set(0x00000103)
	for 0 != sceBit(0x64, 11) {
	}
	sceReg(0x64).Set(0x00000008)
	sceReg(0x68).Set(0x00000005)
	sceReg(0x7C).Set(0x00000001)
	sceReg(0x78).Set(0x00000005)
	sceReg(0x14).Set(0x70303005)
	sceReg(0x10).Set(0xb785467c)
	sceReg(0x14).Set(0x70303015)
	sceReg(0x1D0).Set(0x00000000)
	sceReg(0x1D0).Set(0x00000000)
	for 0 != sceBit(0x00, 31) {
	}
	sceReg(0x138).Set(0xf597806A)
	sceReg(0xF0).Set(0x00000000)
	sceReg(0x10C).Set(0x00010001)
	sceReg(0xEC).Set(0x00000c00)
	sceReg(0x1D0).Set(0x00000000)
	sceReg(0x00).Set(0x08008802)
	sceReg(0x80).Set(0x00000001)
	sceReg(0xA4).Set(0x00000008)
	sceReg(0x8C).Set(0xfffff1df)
	for 0 != sceBit(0x64, 11) {
	}
	sceReg(0x64).Set(0x00000008)
	sceReg(0x68).Set(0x00000005)
	sceReg(0x7C).Set(0x00000001)
	sceReg(0x78).Set(0x00000005)
	sceReg(0x14).Set(0x10300007)
	sceReg(0x10).Set(0x9a59a424)
	sceReg(0x14).Set(0x10300017)
	sceReg(0x1D0).Set(0x00000000)
	sceReg(0x1D0).Set(0x00000000)
	for 0 != sceBit(0x00, 31) {
	}
}

// HW_SCE_SelfCheck1Sub (hw_sce_p01.c)
func sceSelfCheck1Sub() error {
	sceReg(0x1D0).Set(0x00000000)
	sceSelfCheck1SubSub()
	sceReg(0x138).Set(0xf597806A)
	sceReg(0xF0).Set(0x00000000)
	sceReg(0x04).Set(0x00000001)
	if 0x0 != (sceReg(0x1BC).Get() & 0x1f) {
		return errSCEResourceConflict
	}
	sceReg(0x80).Set(0x00000001)
	for 0 != sceBit(0x64, 11) {
	}
	sceReg(0x64).Set(0x00000008)
	sceReg(0x84).Set(0x00010101)
	sceReg(0x13C).Set(0x00000F00)
	sceReg(0x88).Set(0x00008003)
	sceReg(0x104).Set(0x00000351)
	sceFunc002(bits.ReverseBytes32(0x4c1d2aff), bits.ReverseBytes32(0x60ebc80a), bits.ReverseBytes32(0xdf041ee8), bits.ReverseBytes32(0x394548fd))
	sceReg(0x88).Set(0x00000000)
	sceReg(0x104).Set(0x00000351)
	sceReg(0xA4).Set(0x400f380d)
	for 1 != sceBit(0x104, 31) {
	}
	sceReg(0x100).Set(0xe6be653c)
	sceReg(0x100).Set(0xcfa7022c)
	sceReg(0x100).Set(0xb7f12cbf)
	sceReg(0x100).Set(0x7eb98ec1)
	sceFunc002(bits.ReverseBytes32(0x851be22b), bits.ReverseBytes32(0xa6e93a47), bits.ReverseBytes32(0x5714620a), bits.ReverseBytes32(0x5f2d7b1f))
	sceFunc001(bits.ReverseBytes32(0xc0a8e4c8), bits.ReverseBytes32(0xb08ee757), bits.ReverseBytes32(0x6bd1dd36), bits.ReverseBytes32(0x11fc0e56))
	sceReg(0x04).Set(0x00001001)
	sceReg(0x1D0).Set(0x00000000)
	if 0 == (sceBit(0x18, 13)) {
		sceReg(0x1BC).Set(0x00000020)
		return errSCEFail
	} else {
		sceReg(0x13C).Set(0x00000201)
		sceFunc003(bits.ReverseBytes32(0x7153c22d), bits.ReverseBytes32(0xb402a12d), bits.ReverseBytes32(0x355fb000), bits.ReverseBytes32(0x55e578a7))
		sceReg(0x1BC).Set(0x00000040)
		for 0 != sceBit(0x18, 12) {
		}
		return nil
	}
}

// HW_SCE_SelfCheck2SubSub (hw_sce_subprc02.c)
func sceSelfCheck2SubSub() {
	sceReg(0x104).Set(0x00000051)
	sceReg(0xA4).Set(0x40083a8c)
	for 1 != sceBit(0x104, 31) {
	}
	sceReg(0x100).Set(bits.ReverseBytes32(0x63a83a19))
	sceReg(0x104).Set(0x00000051)
	sceReg(0xA4).Set(0x00010804)
	for 1 != sceBit(0x104, 31) {
	}
	sceReg(0x100).Set(bits.ReverseBytes32(0x00000000))
	sceReg(0xEC).Set(0x00000800)
	sceReg(0x1D0).Set(0x00000000)
	sceReg(0xE0).Set(0x80880000)
	sceReg(0x1D0).Set(0x00000000)
	sceReg(0x00).Set(0x00008023)
	for 0 != sceBit(0x00, 25) {
	}
	sceReg(0x1C).Set(0x00001800)
	sceReg(0xEC).Set(0x0000b460)
	sceReg(0x1D0).Set(0x00000000)
	sceReg(0xEC).Set(0x00000002)
	sceReg(0x1D0).Set(0x00000000)
	sceReg(0xEC).Set(0x0000b4e0)
	sceReg(0x1D0).Set(0x00000000)
	sceReg(0xEC).Set(0x00400003)
	sceReg(0x1D0).Set(0x00000000)
	sceReg(0xA4).Set(0xc0200c1e)
	for iLoop := 0; iLoop < 1024; iLoop++ {
		sceReg(0xE0).Set(0x80010020)
		sceReg(0x1D0).Set(0x00000000)
		sceReg(0x00).Set(0x00008407)
		for 0 != sceBit(0x00, 25) {
		}
		sceReg(0x1C).Set(0x00001800)
		sceReg(0xEC).Set(0x000034c1)
		sceReg(0x1D0).Set(0x00000000)
		for jLoop := 0; jLoop < 32; jLoop++ {
			sceReg(0xEC).Set(0x0c016cc6)
			sceReg(0x1D0).Set(0x00000000)
			sceReg(0xEC).Set(0x100008c7)
			sceReg(0x1D0).Set(0x00000000)
		}
		sceReg(0xE0).Set(0x810100c0)
		sceReg(0x1D0).Set(0x00000000)
		sceReg(0x00).Set(0x00001807)
		for 0 != sceBit(0x00, 25) {
		}
		sceReg(0x1C).Set(0x00001800)
		for jLoop := 0; jLoop < 8; jLoop++ {
			sceReg(0xEC).Set(0x00003441)
			sceReg(0x1D0).Set(0x00000000)
			sceReg(0xEC).Set(0x00008c40)
			sceReg(0x1D0).Set(0x00000000)
			sceReg(0xEC).Set(0x0000000f)
			sceReg(0x1D0).Set(0x00000000)
			sceReg(0xEC).Set(0x00000800)
			sceReg(0x1D0).Set(0x00000000)
			sceReg(0xEC).Set(0x00000884)
			sceReg(0x1D0).Set(0x00000000)
			for kLoop := 0; kLoop < 16; kLoop++ {
				sceReg(0xEC).Set(0x010038a0)
				sceReg(0x1D0).Set(0x00000000)
				sceReg(0xEC).Set(0x38000844)
				sceReg(0x1D0).Set(0x00000000)
				sceReg(0xEC).Set(0x10002ca0)
				sceReg(0x1D0).Set(0x00000000)
				sceReg(0xEC).Set(0x01003ca0)
				sceReg(0x1D0).Set(0x00000000)
				sceReg(0xEC).Set(0x00002403)
				sceReg(0x1D0).Set(0x00000000)
				sceReg(0xEC).Set(0x00002c80)
				sceReg(0x1D0).Set(0x00000000)
			}
			sceReg(0xEC).Set(0x00046821)
			sceReg(0x1D0).Set(0x00000000)
		}
	}
	for 0 != sceBit(0xA8, 6) {
	}
	sceReg(0xA4).Set(0x00000000)
	sceReg(0x1D0).Set(0x00000000)
	sceReg(0x1C).Set(0x00000400)
	sceReg(0xEC).Set(0x00000821)
	sceReg(0x1D0).Set(0x00000000)
	sceReg(0xEC).Set(0x0000b480)
	sceReg(0x1D0).Set(0x00000000)
	sceReg(0xEC).Set(0x00000B50)
	sceReg(0x1D0).Set(0x00000000)
	sceReg(0xEC).Set(0x00000800)
	sceReg(0x1D0).Set(0x00000000)
	sceReg(0xEC).Set(0x00000863)
	sceReg(0x1D0).Set(0x00000000)
	sceReg(0xEC).Set(0x000008c6)
	sceReg(0x1D0).Set(0x00000000)
	for iLoop := 0; iLoop < 16; iLoop++ {
		sceReg(0xEC).Set(0x010038a0)
		sceReg(0x1D0).Set(0x00000000)
		sceReg(0xEC).Set(0x30002885)
		sceReg(0x1D0).Set(0x00000000)
		sceReg(0xEC).Set(0x00070020)
		sceReg(0x1D0).Set(0x00000000)
		sceReg(0xEC).Set(0x00005023)
		sceReg(0x1D0).Set(0x00000000)
		sceReg(0xEC).Set(0x00000080)
		sceReg(0x1D0).Set(0x00000000)
		sceReg(0xEC).Set(0x000024c5)
		sceReg(0x1D0).Set(0x00000000)
		sceReg(0xEC).Set(0x0000a400)
		sceReg(0x1D0).Set(0x00000000)
		sceReg(0xEC).Set(0x00000002)
		sceReg(0x1D0).Set(0x00000000)
		sceReg(0xEC).Set(0x00002c60)
		sceReg(0x1D0).Set(0x00000000)
	}
	sceReg(0xEC).Set(0x380088c0)
	sceReg(0x1D0).Set(0x00000000)
	sceReg(0xEC).Set(0x00002000)
	sceReg(0x1D0).Set(0x00000000)
	sceReg(0xE0).Set(0x00000080)
	sceReg(0x1C).Set(0x00260000)
	sceReg(0x1C).Set(0x00402000)
	sceReg(0x1D0).Set(0x00000000)
	sceReg(0xEC).Set(0x38008820)
	sceReg(0x1D0).Set(0x00000000)
	sceReg(0xEC).Set(0x00000000)
	sceReg(0x1D0).Set(0x00000000)
	sceReg(0xE0).Set(0x00000080)
	sceReg(0x1C).Set(0x00A60000)
}

// HW_SCE_SelfCheck2Sub (hw_sce_p02.c)
func sceSelfCheck2Sub() error {
	if 0x0 != (sceReg(0x1BC).Get() & 0x1f) {
		return errSCEResourceConflict
	}
	sceReg(0x84).Set(0x00000201)
	sceReg(0x108).Set(0x00000000)
	sceReg(0xEC).Set(0x3000a800)
	sceReg(0x1D0).Set(0x00000000)
	sceReg(0xEC).Set(0x00000003)
	sceReg(0x1D0).Set(0x00000000)
	sceReg(0xEC).Set(0x00010020)
	sceReg(0x1D0).Set(0x00000000)
	sceReg(0xEC).Set(0x00000800)
	sceReg(0x1D0).Set(0x00000000)
	sceReg(0xEC).Set(0x00000080)
	sceReg(0x1D0).Set(0x00000000)
	sceFunc001(0x0ffbd2c9, 0xaa8ff051, 0x6a474c72, 0x43516ad7)
	sceReg(0xEC).Set(0x00007c00)
	sceReg(0x1D0).Set(0x00000000)
	sceReg(0x1C).Set(0x00600000)
	sceReg(0x1D0).Set(0x00000000)
	if 0x00000000 == (sceReg(0x1C).Get() & 0xff000000) {
		for 0 != sceBit(0x64, 11) {
		}
		sceReg(0x64).Set(0x00000008)
		for 0 != sceBit(0x64, 11) {
		}
		sceReg(0x64).Set(0x0000005C)
		sceFunc002(0x3c4a5c81, 0x208257cd, 0x5b474dd8, 0x01b5a09d)
	} else if 0x01000000 == (sceReg(0x1C).Get() & 0xff000000) {
		for 0 != sceBit(0x64, 11) {
		}
		sceReg(0x64).Set(0x00000008)
		for 0 != sceBit(0x64, 11) {
		}
		sceReg(0x64).Set(0x0000005e)
		sceFunc002(0x41db671f, 0x82356453, 0xb3918a3b, 0x3859a49c)
	} else if 0x02000000 == (sceReg(0x1C).Get() & 0xff000000) {
		for 0 != sceBit(0x64, 11) {
		}
		sceReg(0x64).Set(0x00000008)
		for 0 != sceBit(0x64, 11) {
		}
		sceReg(0x64).Set(0x0000005d)
		sceFunc002(0x33c7fc89, 0xb0cd3eb8, 0xa2a73968, 0xd8ba9e19)
	}
	sceReg(0xA4).Set(0x00040804)
	sceReg(0xE0).Set(0x81010000)
	sceReg(0x1D0).Set(0x00000000)
	sceReg(0x00).Set(0x00001807)
	for 0 != sceBit(0x00, 25) {
	}
	sceReg(0x1C).Set(0x00001800)
	sceSelfCheck2SubSub()
	for 0 != sceBit(0x64, 11) {
	}
	sceReg(0x104).Set(0x00000051)
	sceReg(0xA4).Set(0x00000684)
	for 1 != sceBit(0x104, 31) {
	}
	sceReg(0x100).Set(bits.ReverseBytes32(0x00000000))
	sceReg(0xE0).Set(0x80010000)
	sceReg(0x1D0).Set(0x00000000)
	sceReg(0x00).Set(0x00008107)
	for 0 != sceBit(0x00, 25) {
	}
	sceReg(0x1C).Set(0x00001800)
	sceReg(0x00).Set(0x0000010f)
	for 0 != sceBit(0x00, 25) {
	}
	sceReg(0x1C).Set(0x00001800)
	sceReg(0xEC).Set(0x00002c00)
	sceReg(0x1D0).Set(0x00000000)
	sceFunc001(0xb9375233, 0x86b67a72, 0x6f0ee8f9, 0x71ff9697)
	sceReg(0x1C).Set(0x00400000)
	sceReg(0x1D0).Set(0x00000000)
	if 1 == (sceBit(0x1C, 22)) {
		sceFunc003(0x48ed8c84, 0xb2d01ece, 0xa0661789, 0xdbb74e30)
		sceReg(0x1BC).Set(0x00000040)
		for 0 != sceBit(0x18, 12) {
		}
		return errSCERetry
	} else {
		for 0 != sceBit(0x64, 11) {
		}
		sceReg(0x64).Set(0x0000001c)
		sceReg(0x104).Set(0x00000051)
		sceReg(0xA4).Set(0x00200684)
		for 1 != sceBit(0x104, 31) {
		}
		sceReg(0x100).Set(bits.ReverseBytes32(0x00000000))
		sceReg(0xE0).Set(0x80040000)
		sceReg(0x1D0).Set(0x00000000)
		sceReg(0x00).Set(0x00008113)
		for 0 != sceBit(0x00, 25) {
		}
		sceReg(0x1C).Set(0x00001800)
		sceReg(0xA4).Set(0xc0200c9d)
		sceReg(0x00).Set(0x00001413)
		for 0 != sceBit(0x00, 25) {
		}
		sceReg(0x1C).Set(0x00001800)
		for 0 != sceBit(0x64, 11) {
		}
		sceReg(0x64).Set(0x00000000)
		sceReg(0xE0).Set(0x80040080)
		sceReg(0x1D0).Set(0x00000000)
		sceReg(0x00).Set(0x00008113)
		for 0 != sceBit(0x00, 25) {
		}
		sceReg(0x1C).Set(0x00001800)
		sceFunc001(0x8627d9ac, 0x6d2369bf, 0x733c08b5, 0x97487af9)
		sceReg(0x104).Set(0x00000051)
		sceReg(0xA4).Set(0x000b0804)
		for 1 != sceBit(0x104, 31) {
		}
		sceReg(0x100).Set(bits.ReverseBytes32(0x00000000))
		sceReg(0x104).Set(0x00000351)
		sceReg(0xA4).Set(0x00010805)
		for 1 != sceBit(0x104, 31) {
		}
		sceReg(0x100).Set(bits.ReverseBytes32(0x00000000))
		sceReg(0x100).Set(bits.ReverseBytes32(0x00000000))
		sceReg(0x100).Set(bits.ReverseBytes32(0x00000000))
		sceReg(0x100).Set(bits.ReverseBytes32(0x00000001))
		sceFunc001(0x5a86b499, 0x9e5788da, 0x09eddf92, 0xba75eec3)
		sceReg(0xB0).Set(0x00000100)
		sceReg(0xA4).Set(0x0020b6bf)
		sceReg(0xE0).Set(0x81080000)
		sceReg(0x1D0).Set(0x00000000)
		sceReg(0x00).Set(0x00001823)
		for 0 != sceBit(0x00, 25) {
		}
		sceReg(0x1C).Set(0x00001800)
		sceReg(0xA4).Set(0x000b0805)
		sceReg(0x00).Set(0x00001113)
		for 0 != sceBit(0x00, 25) {
		}
		sceReg(0x1C).Set(0x00001800)
		sceReg(0xA4).Set(0x00010805)
		sceReg(0x00).Set(0x00001113)
		for 0 != sceBit(0x00, 25) {
		}
		sceReg(0x1C).Set(0x00001800)
		sceFunc001(0xa0a89032, 0x36a7c63d, 0x750cd4f0, 0x8740312f)
		sceReg(0x104).Set(0x00000251)
		sceReg(0xA4).Set(0x0020363c)
		for 1 != sceBit(0x104, 31) {
		}
		sceReg(0x100).Set(bits.ReverseBytes32(0x00000000))
		sceReg(0xA4).Set(0x002036bc)
		for 1 != sceBit(0x104, 31) {
		}
		sceReg(0x100).Set(bits.ReverseBytes32(0x00000000))
		sceReg(0xA4).Set(0x002036bc)
		for 1 != sceBit(0x104, 31) {
		}
		sceReg(0x100).Set(bits.ReverseBytes32(0x00000000))
		sceReg(0xA4).Set(0x00060805)
		sceReg(0x00).Set(0x00001113)
		for 0 != sceBit(0x00, 25) {
		}
		sceReg(0x1C).Set(0x00001800)
		sceReg(0x104).Set(0x00000151)
		sceReg(0xA4).Set(0x0021340c)
		for 1 != sceBit(0x104, 31) {
		}
		sceReg(0x100).Set(bits.ReverseBytes32(0x00000000))
		sceReg(0xA4).Set(0x000b0805)
		sceReg(0x00).Set(0x00001113)
		for 0 != sceBit(0x00, 25) {
		}
		sceReg(0x1C).Set(0x00001800)
		sceReg(0xA4).Set(0x01000684)
		for 1 != sceBit(0x104, 31) {
		}
		sceReg(0x100).Set(bits.ReverseBytes32(0x00000000))
		sceFunc001(0x3788782d, 0x0b828de3, 0xbd8bcd51, 0xbd9bc999)
		sceReg(0xA4).Set(0x000d0805)
		sceReg(0x00).Set(0x00001113)
		for 0 != sceBit(0x00, 25) {
		}
		sceReg(0x1C).Set(0x00001800)
		sceFunc001(0xbebbf494, 0x95c03fa1, 0x5ae6458c, 0xc0016389)
		sceReg(0x104).Set(0x00000251)
		sceReg(0xA4).Set(0x0020363c)
		for 1 != sceBit(0x104, 31) {
		}
		sceReg(0x100).Set(bits.ReverseBytes32(0x00000000))
		sceReg(0xA4).Set(0x002036bc)
		for 1 != sceBit(0x104, 31) {
		}
		sceReg(0x100).Set(bits.ReverseBytes32(0x00000000))
		sceReg(0xA4).Set(0x002036bc)
		for 1 != sceBit(0x104, 31) {
		}
		sceReg(0x100).Set(bits.ReverseBytes32(0x00000000))
		sceReg(0xA4).Set(0x00060805)
		sceReg(0x00).Set(0x00001113)
		for 0 != sceBit(0x00, 25) {
		}
		sceReg(0x1C).Set(0x00001800)
		sceReg(0x104).Set(0x00000151)
		sceReg(0xA4).Set(0x0021340c)
		for 1 != sceBit(0x104, 31) {
		}
		sceReg(0x100).Set(bits.ReverseBytes32(0x00000000))
		sceReg(0xA4).Set(0x000b0805)
		sceReg(0x00).Set(0x00001113)
		for 0 != sceBit(0x00, 25) {
		}
		sceReg(0x1C).Set(0x00001800)
		sceReg(0xA4).Set(0x01000684)
		for 1 != sceBit(0x104, 31) {
		}
		sceReg(0x100).Set(bits.ReverseBytes32(0x00000000))
		sceFunc001(0xa6b90b54, 0x61ab03a7, 0x2ce6e649, 0x19ed264b)
		sceReg(0x04).Set(0x00000113)
		for 1 != sceBit(0x04, 30) {
		}
		sceSRAM[4+0+0] = sceReg(0x100).Get()
		sceSRAM[4+0+1] = sceReg(0x100).Get()
		sceSRAM[4+0+2] = sceReg(0x100).Get()
		sceSRAM[4+0+3] = sceReg(0x100).Get()
		sceReg(0x13C).Set(0x00000202)
		sceFunc003(0xe729aae7, 0x00446087, 0x8445ae02, 0x63abd977)
		sceReg(0x1BC).Set(0x00000040)
		for 0 != sceBit(0x18, 12) {
		}
		return nil
	}
}

// HW_SCE_GenerateRandomNumberSub (hw_sce_p09.c)
func sceGenerateRandomNumberSub(OutData_Text *[4]uint32) error {
	if 0x0 != (sceReg(0x1BC).Get() & 0x1f) {
		return errSCEResourceConflict
	}
	sceReg(0x84).Set(0x00000901)
	sceReg(0x108).Set(0x00000000)
	sceFunc001(0x3f063139, 0xcb903ce7, 0x4c5616a7, 0x4970827a)
	sceReg(0x104).Set(0x00000251)
	sceReg(0xA4).Set(0x0020363c)
	for 1 != sceBit(0x104, 31) {
	}
	sceReg(0x100).Set(bits.ReverseBytes32(0x00000000))
	sceReg(0xA4).Set(0x002036bc)
	for 1 != sceBit(0x104, 31) {
	}
	sceReg(0x100).Set(bits.ReverseBytes32(0x00000000))
	sceReg(0xA4).Set(0x002036bc)
	for 1 != sceBit(0x104, 31) {
	}
	sceReg(0x100).Set(bits.ReverseBytes32(0x00000000))
	sceReg(0xA4).Set(0x00060805)
	sceReg(0x00).Set(0x00001113)
	for 0 != sceBit(0x00, 25) {
	}
	sceReg(0x1C).Set(0x00001800)
	sceReg(0x104).Set(0x00000151)
	sceReg(0xA4).Set(0x0021340c)
	for 1 != sceBit(0x104, 31) {
	}
	sceReg(0x100).Set(bits.ReverseBytes32(0x00000000))
	sceReg(0xA4).Set(0x000b0805)
	sceReg(0x00).Set(0x00001113)
	for 0 != sceBit(0x00, 25) {
	}
	sceReg(0x1C).Set(0x00001800)
	sceReg(0xA4).Set(0x01000684)
	for 1 != sceBit(0x104, 31) {
	}
	sceReg(0x100).Set(bits.ReverseBytes32(0x00000000))
	sceFunc001(0x19e279b0, 0x849def2c, 0xc9afeb32, 0xc5e5e8c0)
	sceReg(0x04).Set(0x00000112)
	for 1 != sceBit(0x04, 30) {
	}
	OutData_Text[0] = sceReg(0x100).Get()
	OutData_Text[1] = sceReg(0x100).Get()
	OutData_Text[2] = sceReg(0x100).Get()
	OutData_Text[3] = sceReg(0x100).Get()
	sceFunc003(0x3471330b, 0x4e06dd6c, 0x6e2f6a05, 0x1300bca9)
	sceReg(0x1BC).Set(0x00000040)
	for 0 != sceBit(0x18, 12) {
	}
	return nil
}
