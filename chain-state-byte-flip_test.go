package main

import (
	"os"
	"testing"

	"github.com/skycoin/skycoin/src/cipher"

	chain "github.com/skycoin/cx-chain/cx-chain.state"
)

// chainStateByteFlipMasks are the masks a byte of a state is flipped with,
// one damage at a time: the low bit and every bit.
var chainStateByteFlipMasks = []byte{0x01, 0xff}

// chainStateByteFlipAllEnv makes TestFunctionalChainStateByteFlip flip
// every byte of each state with every mask, which takes several minutes.
const chainStateByteFlipAllEnv = "CX_CHAIN_STATE_BYTE_FLIP_ALL"

// chainStateByteFlipStride is the distance between the bytes the test
// flips without chainStateByteFlipAllEnv. The start moves with the mask,
// so the two masks flip different bytes.
const chainStateByteFlipStride = 13

// TestFunctionalChainStateByteFlip flips bytes of the genesis state of each
// example and applies the first call of the example to it. Each damaged
// state runs or is refused, and none ends the process with a Go panic or
// an assert.
func TestFunctionalChainStateByteFlip(t *testing.T) {
	stride := chainStateByteFlipStride
	if os.Getenv(chainStateByteFlipAllEnv) == "1" {
		stride = 1
	}
	spec := chainSpecDefault()
	flips, refusals := 0, 0
	for _, name := range []string{"bank.cx", "contract.cx", "counter.cx", "genetic.cx", "number.cx", "slices.cx", "views.cx"} {
		var genesis chain.Step
		if name == "bank.cx" {
			_, secretKey := cipher.GenerateKeyPair()
			steps, _, _ := chainTestBankPublish(t, spec, chainTestBankCopy(t, t.TempDir(), []int{0, 1, 2}), secretKey)
			genesis = steps[0]
		} else {
			genesis, _ = chainTestGenesis(t, spec, name)
		}
		call := chainTestCalls(t, name)[0]
		for maskIndex, mask := range chainStateByteFlipMasks {
			for offset := maskIndex % stride; offset < len(genesis.StepState); offset += stride {
				state := append([]byte(nil), genesis.StepState...)
				state[offset] ^= mask
				var problem *chain.Refusal
				captureStdout(t, func() { _, problem = chain.StepApply(state, spec, call) })
				flips++
				if problem != nil {
					refusals++
				}
			}
		}
	}
	t.Logf("%d byte flips, %d refused", flips, refusals)
}
