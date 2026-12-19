package main

import (
	"fmt"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
)

// chainRandomStateHashes are the hashes of the compiled image and the state
// after genesis of genetic.cx, as cx gave them before #822 made rand the
// random library. Chain mode seeds rand, so the gate must leave them alone.
var chainRandomStateHashes = "73105d36268a0846dd788f4560418635918e827a997282fe1885ab49289b2940 75b530883d3eae242a77e36a41c7ede1ef12e225898aeaa63ef5bd1afc936f5b"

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
