package main

import (
	"fmt"
	"testing"
)

// The example string after step 11, from the puzzle text (seed "abcde").
const example = "abcdeacbedccaedebcaecdebcaaccdebcdeaccdebbedeaccdeacbedeaccdceacbedeacc"

func TestFindInSeed(t *testing.T) {
	p := pass{seed: "abcde"}

	// Every position of the example string, counted from 1 as in the puzzle
	for i, want := range example {
		pos := i + 1
		t.Run(fmt.Sprintf("p=%d", pos), func(t *testing.T) {
			if got := findInSeed(p, pos); got != want {
				t.Errorf("findInSeed(%d) = %q, want %q", pos, got, want)
			}
		})
	}

	// Part 2 example: 8 letters starting at 100000000000060 are "edebcaac"
	start := 100000000000060
	for i, want := range "edebcaac" {
		pos := start + i
		t.Run(fmt.Sprintf("p=%d", pos), func(t *testing.T) {
			if got := findInSeed(p, pos); got != want {
				t.Errorf("findInSeed(%d) = %q, want %q", pos, got, want)
			}
		})
	}
}
