package main

import (
	"fmt"
	"testing"
)

// The example string after step 11, from the puzzle text (seed "abcde").
const example = "abcdeacbedccaedebcaecdebcaaccdebcdeaccdebbedeaccdeacbedeaccdceacbedeacc"

// The functions under test, by name. They must give the same results.
var finders = map[string]func(pass, int) rune{
	"sqrt":   findInSeed,
	"binary": findInSeedBinary,
}

func TestFindInSeed(t *testing.T) {
	p := pass{seed: "abcde"}

	for name, find := range finders {
		// Every position of the example string, counted from 1 as in the puzzle
		for i, want := range example {
			pos := i + 1
			t.Run(fmt.Sprintf("%s/p=%d", name, pos), func(t *testing.T) {
				if got := find(p, pos); got != want {
					t.Errorf("%s(%d) = %q, want %q", name, pos, got, want)
				}
			})
		}

		// Part 2 example: 8 letters starting at 100000000000060 are "edebcaac"
		start := 100000000000060
		for i, want := range "edebcaac" {
			pos := start + i
			t.Run(fmt.Sprintf("%s/p=%d", name, pos), func(t *testing.T) {
				if got := find(p, pos); got != want {
					t.Errorf("%s(%d) = %q, want %q", name, pos, got, want)
				}
			})
		}
	}
}

// Run with: just test -run '^$' -bench FindInSeed
func BenchmarkFindInSeed(b *testing.B) {
	p := pass{seed: "spwrnjck"}
	start := 100000000000000 + 1680

	for name, find := range finders {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				for pos := start; pos < start+16; pos++ {
					find(p, pos)
				}
			}
		})
	}
}
