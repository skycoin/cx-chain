package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"testing"
)

// chainStateHeaderSizeBytes is the fixed header of a serialized program,
// the magic CXPROGRM, the format version, the pointer size and the language
// version. See "Serialized form" in docs/IR.md of skycoin-cx.
const chainStateHeaderSizeBytes = 8 + 4 + 4 + 8

// The sections of a serialized program in the order they are written.
const (
	chainStateSectionProgram = iota
	chainStateSectionStrings
	chainStateSectionPackages
	chainStateSectionStructs
	chainStateSectionFunctions
)

// chainStateSectionOffsets returns the offset of the size prefix of each
// section of state and the offset of its body.
func chainStateSectionOffsets(t *testing.T, state []byte) (prefixes []int, bodies []int) {
	t.Helper()
	for offset := chainStateHeaderSizeBytes; offset < len(state); {
		size, n := binary.Uvarint(state[offset:])
		if n <= 0 {
			t.Fatalf("section size at %d does not read", offset)
		}
		prefixes = append(prefixes, offset)
		bodies = append(bodies, offset+n)
		offset += n + int(size)
	}
	return prefixes, bodies
}

// chainStateUvarintSkip returns the offset after the count unsigned varints
// at offset of state.
func chainStateUvarintSkip(t *testing.T, state []byte, offset int, count int) int {
	t.Helper()
	for range count {
		_, n := binary.Uvarint(state[offset:])
		if n <= 0 {
			t.Fatalf("varint at %d does not read", offset)
		}
		offset += n
	}
	return offset
}

// chainStateVarintSkip is chainStateUvarintSkip for signed varints.
func chainStateVarintSkip(t *testing.T, state []byte, offset int, count int) int {
	t.Helper()
	for range count {
		_, n := binary.Varint(state[offset:])
		if n <= 0 {
			t.Fatalf("varint at %d does not read", offset)
		}
		offset += n
	}
	return offset
}

// chainStateStringMainOffset returns the offset of the Gid of the name main
// in the strings section, after the strings and the frozen flag.
func chainStateStringMainOffset(t *testing.T, state []byte, body int) int {
	t.Helper()
	count, n := binary.Uvarint(state[body:])
	offset := body + n
	for range count {
		length, n := binary.Varint(state[offset:])
		offset += n + int(max(length, 0))
	}
	return offset + 1
}

// chainStateFunctionLiveOffset returns the offset of the live flag of the
// last slot of the function manager. The manager section is Cap, Next,
// Retired and Len, the growable flag and the free slots, then for each
// slot its generation, its live flag and a live function, whose first
// field is its slot index.
func chainStateFunctionLiveOffset(t *testing.T, state []byte, body int) int {
	t.Helper()
	offset := chainStateUvarintSkip(t, state, body, 1)
	next, _ := binary.Uvarint(state[offset:])
	offset = chainStateUvarintSkip(t, state, offset, 3) + 1
	free, n := binary.Varint(state[offset:])
	offset = chainStateUvarintSkip(t, state, offset+n, int(max(free, 0)))
	live := -1
	for slot := range next {
		index := binary.AppendVarint(nil, int64(slot))
		found := bytes.Index(state[offset:], append([]byte{1, 1}, index...))
		if found < 0 {
			t.Fatalf("function slot %d is not found", slot)
		}
		live = offset + found + 1
		offset = live + 1
	}
	return live
}

// A chain state that does not load is refused with the text of what is
// wrong, the section it is in and the manager it names.
func TestFunctionalChainStateLoadRefusalText(t *testing.T) {
	spec := chainSpecDefault()
	genesis, _ := chainTestGenesis(t, spec, "counter.cx")
	state := genesis.StepState
	prefixes, bodies := chainStateSectionOffsets(t, state)
	if len(prefixes) <= chainStateSectionFunctions {
		t.Fatalf("the state has %d sections", len(prefixes))
	}
	stringsPrefix := prefixes[chainStateSectionStrings]
	mainGid := chainStateStringMainOffset(t, state, bodies[chainStateSectionStrings])
	mainGidDamaged := append([]byte(nil), state[mainGid:]...)
	mainGidDamaged[0] = 0xff
	mainGidValue, _ := binary.Varint(mainGidDamaged)
	functionCap, n := binary.Uvarint(state[bodies[chainStateSectionFunctions]:])
	functionNext, _ := binary.Uvarint(state[bodies[chainStateSectionFunctions]+n:])
	functionLen := chainStateUvarintSkip(t, state, bodies[chainStateSectionFunctions], 3)
	functionLive := chainStateFunctionLiveOffset(t, state, bodies[chainStateSectionFunctions])
	for _, testCase := range []struct {
		name   string
		damage func(state []byte) []byte
		want   string
	}{
		{"truncated", func(state []byte) []byte { return state[:len(state)/2] }, "the state does not load: serialized program is truncated"},
		{"magic", func(state []byte) []byte { state[0] ^= 1; return state }, "the state does not load: not a serialized CX program"},
		{"strings section truncated", func(state []byte) []byte { state[stringsPrefix] = 1; return state }, "the state does not load: strings section: serialized program is truncated"},
		{"string Gid", func(state []byte) []byte { state[mainGid] = 0xff; return state }, fmt.Sprintf("the state does not load: strings section: serialized program is malformed: string Gid %#x", mainGidValue)},
		{"function manager counts", func(state []byte) []byte { state[functionLen] = 3; return state }, fmt.Sprintf("the state does not load: functions section: serialized program is malformed: CXFunctionMng has Cap %d, Next %d, Len 3, 0 free and 0 retired slots", functionCap, functionNext)},
		{"function manager live slots", func(state []byte) []byte { state[functionLive] = 0; return state }, fmt.Sprintf("the state does not load: functions section: serialized program is malformed: CXFunctionMng has %d live slots, Len %d", functionNext-1, functionNext)},
	} {
		damaged := testCase.damage(append([]byte(nil), state...))
		refusal := chainTestApplyRefusal(t, spec, damaged, "bc.incCounter")
		if string(refusal.RefusalDescriptionText) != testCase.want {
			t.Errorf("%s: refused with %q, want %q", testCase.name, refusal.RefusalDescriptionText, testCase.want)
		}
	}
}
