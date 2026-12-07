package main

import (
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

// func TestPart1(t *testing.T) {
// 	runTests(t, solve1, []testCase{
// 		{`test`, 0},
// 	})
// }
//
// func TestPart2(t *testing.T) {
// 	runTests(t, solve2, []testCase{
// 		{`test`, 0},
// 	})
// }
