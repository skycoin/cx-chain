package main

import (
	"fmt"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
)

// chainRandomStateHashes are the hashes of the compiled image and the state
// after genesis of genetic.cx, as cx gave them before #822 made rand the
// random library. Chain mode seeds rand, so the gate must leave them alone.
var chainRandomStateHashes = "08ea40051f923878d4789404f30bae00f1e5c17fa9c96087a8545ad5d725b0e4 6ebeefb9bb2622c92b79557e59150e49fb51ad301d86138483996b0f864f9ef1"

// TestFunctionalChainRandomStateHash fails when gating the random library
// changes the state of a chain that draws random numbers. A change of the
// language version changes the hashes too, and then they are updated here.
func TestFunctionalChainRandomStateHash(t *testing.T) {
	if valuetypes.PointerSizeBytes != 4 {
		t.Skip("the hashes are of the default 4 byte pointers")
	}
	step, _ := chainTestGenesis(t, chainSpecDefault(), "genetic.cx")
	if got := fmt.Sprintf("%x %x", step.StepPreviousHash, step.StepHash); got != chainRandomStateHashes {
		t.Errorf("genesis of genetic.cx hashes to %s, want %s", got, chainRandomStateHashes)
	}
}
