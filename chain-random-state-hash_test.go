package main

import (
	"fmt"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
)

// chainRandomStateHashes are the hashes of the compiled image and the state
// after genesis of genetic.cx, as cx gave them before #822 made rand the
// random library. Chain mode seeds rand, so the gate must leave them alone.
var chainRandomStateHashes = "4e4fb7eacc653e02ead1757d2831a649279f7f1ae3c1f5b6f809c857c7239968 f5e78540908f8178cebd3685b69fffdcff39c497321704be0c4d6388b0f78281"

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
