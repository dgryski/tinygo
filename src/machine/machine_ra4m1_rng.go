//go:build ra4m1

package machine

import (
	"device/renesas"
	"errors"
	"runtime/volatile"
	"unsafe"
)

// The SCE5 register interface is undocumented. Register offsets and sequences
// follow the Renesas FSP, ra/fsp/src/r_sce/crypto_procedures/src/sce5/plainkey.
const sceBase = 0x400C0000

var (
	errSCEResourceConflict = errors.New("machine: SCE resource conflict")
	errSCEFail             = errors.New("machine: SCE self check failed")
	errSCERetry            = errors.New("machine: SCE self check needs retry")
	errSCENotInitialized   = errors.New("machine: SCE not initialized")
)

// sceSRAM is the FSP's S_RAM scratch area, written by HW_SCE_SelfCheck2Sub.
var sceSRAM [32]uint32

var (
	sceInitDone bool
	sceInitErr  = errSCENotInitialized
	rngWords    [4]uint32
	rngLeft     int
)

func sceReg(off uintptr) *volatile.Register32 {
	return (*volatile.Register32)(unsafe.Pointer(sceBase + off))
}

func sceBit(off uintptr, n uint) uint32 {
	return sceReg(off).Get() >> n & 1
}

// sceInit follows HW_SCE_McuSpecificInit in
// ra/fsp/src/r_sce/crypto_procedures/src/sce5/plainkey/adaptors/r_sce_adapt.c.
func sceInit() error {
	renesas.MSTP.MSTPCRC.ClearBits(renesas.MSTP_MSTPCRC_MSTPC31)
	_ = renesas.MSTP.MSTPCRC.Get()

	sceSoftwareResetSub()
	if err := sceSelfCheck1Sub(); err != nil {
		return err
	}

	// Little endian mode, so output words are plain loads.
	sceReg(0x1D4).Set(0x0000ffff)

	var err error
	for i := 0; i < 3; i++ {
		if err = sceSelfCheck2Sub(); err != errSCERetry {
			break
		}
	}
	return err
}

// GetRNG returns 32 bits of cryptographically secure random data from the
// true random number generator in the Secure Crypto Engine (SCE5).
func GetRNG() (uint32, error) {
	if !sceInitDone {
		sceInitErr = sceInit()
		sceInitDone = true
	}
	if sceInitErr != nil {
		return 0, sceInitErr
	}
	if rngLeft == 0 {
		if err := sceGenerateRandomNumberSub(&rngWords); err != nil {
			return 0, err
		}
		rngLeft = len(rngWords)
	}
	rngLeft--
	n := rngWords[rngLeft]
	rngWords[rngLeft] = 0
	return n, nil
}
