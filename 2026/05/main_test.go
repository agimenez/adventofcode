package main

import (
	"fmt"
	"strings"
	"testing"

	. "github.com/agimenez/adventofcode/utils"
)

type testCase struct {
	in   string
	want int
}

// runTests runs solve on each test case as a subtest, named by its input.
// Go changes spaces and newlines in the name to "_", and adds "#01" to repeated names.
// Run one case with: go test -run 'TestPart1/^rgb$'
func runTests(t *testing.T, solve func([]string) int, tests []testCase) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got := solve(ParseInput(strings.NewReader(tt.in)))
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPart1(t *testing.T) {
	runTests(t, solve1, []testCase{
		{`[9] [*9] [/2] [1->9] [oct] [bksp]`, 4268},
	})
}

func TestPart2(t *testing.T) {
	runTests(t, solve2, []testCase{
		{`[9] [*9] [/2] [1->9] [oct] [bksp]`, 35332647},
	})
}

// TestParseButton checks that each button's Op is named after the button,
// and the value it gives for one input. Subtests are named like "[oct](123)".
func TestParseButton(t *testing.T) {
	tests := []struct {
		button string
		in     int
		want   int
	}{
		{"[*9]", 12, 108},
		{"[*0]", 12, 0},
		{"[*12]", 3, 36}, // multi-digit parameter
		{"[/2]", 9, 4},   // integer division
		{"[/2]", -9, -4}, // Go rounds toward zero
		{"[/10]", 123, 12},
		{"[oct]", 123, 173}, // the example from the puzzle
		{"[oct]", 173, 255},
		{"[oct]", 0, 0},
		{"[oct]", 7, 7},
		{"[oct]", 8, 10},
		{"[bksp]", 123, 12},
		{"[bksp]", 7, 0},
		{"[bksp]", 0, 0},
		{"[1->9]", 121, 929},  // replaces every match
		{"[1->9]", 222, 222},  // no match
		{"[12->3]", 1212, 33}, // multi-digit pattern
		{"[0->9]", 100, 199},
		{"[1->]", 11, 0}, // empty result
		// [A]: on 0, set the value to A; otherwise append the digit A.
		{"[9]", 0, 9},
		{"[0]", 0, 0},
		{"[9]", 12, 129},
		{"[0]", 12, 120},
		{"[3]", 7, 73},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s(%d)", tt.button, tt.in), func(t *testing.T) {
			op := parseButton(tt.button)
			if op.name != tt.button {
				t.Errorf("name = %q, want %q", op.name, tt.button)
			}
			if got := op.exec(tt.in); got != tt.want {
				t.Errorf("exec(%d) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}
