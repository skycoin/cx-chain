//go:build !noregexp

package main

import (
	"testing"

	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"

	chain "github.com/skycoin/cx-chain/cx-chain.state"
)

// runtimeFaultChainSource keeps a counter and has a function for each
// runtime fault class a chain call can meet.
const runtimeFaultChainSource = `package bc

var counter i32
var values []i32

func add(amount i32) { global counter
	counter = counter + amount
}

func divide(divisor i32) { global counter
	counter = counter / divisor
}

func read(index i32) { global counter, values
	counter = values[index]
}

func overflow(index i32) {
	var frame [300000]i32
	frame[index] = index
}

func grow(count i32) { global values
	for i := 0; i < count; i++ {
		values = append(values, i)
	}
}

package cx

func main() {
}
`

// TestFunctionalRuntimeFaultChainCallRefused applies a call that faults to a chain
// state. The call is refused with a run refusal, the process keeps running,
// and the state is unchanged: a good call after it reaches the same hash as
// the same good call without the failed one.
func TestFunctionalRuntimeFaultChainCallRefused(t *testing.T) {
	spec := chainSpecDefault()
	// bc.grow fills the heap in about 80 million steps, past the default limit.
	spec.SpecStepLimit = 1_000_000_000
	initProgram()
	chain.SpecMemoryApply(spec)
	astbuild.TemporaryVariableCounter = 0
	compileRunSources(t, []string{"faults.cx"}, []string{runtimeFaultChainSource})
	var genesis chain.Step
	var problem *chain.Refusal
	captureStdout(t, func() { genesis, problem = chain.StepGenesis(astbuild.AST, spec) })
	if problem != nil {
		t.Fatalf("genesis: %s", problem.RefusalDescriptionText)
	}
	state := append([]byte(nil), genesis.StepState...)
	good, _ := chainTestApply(t, spec, genesis.StepState, "bc.add 5")
	for _, text := range []string{"bc.divide 0", "bc.read 3", "bc.read -1", "bc.overflow 0", "bc.grow 100000000"} {
		t.Run(text, func(t *testing.T) {
			call, problem := chain.CallParse(chain.CallLineText(text))
			if problem != nil {
				t.Fatal(problem.RefusalDescriptionText)
			}
			var step chain.Step
			captureStdout(t, func() { step, problem = chain.StepApply(genesis.StepState, spec, call) })
			if problem == nil || problem.RefusalCode != chain.RefusalCodeRun {
				t.Fatalf("call %s gave refusal %+v, want a run refusal", text, problem)
			}
			if step.StepState != nil {
				t.Fatalf("call %s gave a state", text)
			}
			if string(genesis.StepState) != string(state) {
				t.Fatalf("call %s changed the state it was applied to", text)
			}
			after, _ := chainTestApply(t, spec, genesis.StepState, "bc.add 5")
			if after.StepHash != good.StepHash {
				t.Fatalf("after call %s the good call reaches %x, want %x", text, after.StepHash, good.StepHash)
			}
		})
	}
}

// runtimeFaultRegexpSource compiles the expression of each call, so the
// regexp library interns a new one per call.
const runtimeFaultRegexpSource = `package bc

import "sys/regexp"

var counter i32

func add(amount i32) { global counter
	counter = counter + amount
}

func compile(count i32) { global counter
	var r regexp.Regexp
	for i := 0; i < count; i++ {
		r = regexp.MustCompile(sprintf("a%dz", counter + i))
	}
	counter = counter + count
}

package cx

func main() {
}
`

// TestFunctionalRuntimeFaultRegexpCallRepeatEqual applies a call that compiles regular
// expressions twice. Each run has its own expression pool, so nothing one
// call compiles stays in the node, and both reach the same state.
func TestFunctionalRuntimeFaultRegexpCallRepeatEqual(t *testing.T) {
	spec := chainSpecDefault()
	initProgram()
	chain.SpecMemoryApply(spec)
	astbuild.TemporaryVariableCounter = 0
	compileRunSources(t, []string{"regexp-chain.cx"}, []string{runtimeFaultRegexpSource})
	var genesis chain.Step
	var problem *chain.Refusal
	captureStdout(t, func() { genesis, problem = chain.StepGenesis(astbuild.AST, spec) })
	if problem != nil {
		t.Fatalf("genesis: %s", problem.RefusalDescriptionText)
	}
	first, _ := chainTestApply(t, spec, genesis.StepState, "bc.compile 3")
	second, _ := chainTestApply(t, spec, genesis.StepState, "bc.compile 3")
	if first.StepHash != second.StepHash || first.StepStepCount != second.StepStepCount {
		t.Fatalf("bc.compile 3 reaches %x in %d steps, then %x in %d", first.StepHash, first.StepStepCount, second.StepHash, second.StepStepCount)
	}
	if first.StepHash == genesis.StepHash {
		t.Fatal("bc.compile 3 did not change the state")
	}
}
