package main

import (
	"strings"
	"testing"

	"github.com/agimenez/adventofcode/utils"
)

func TestMain(t *testing.T) {
	tests := []struct {
		in  string
		out int
	}{
		{`#...#
.....
.....
.....
#...#`, 1},
		{`.#..#
.....
.....
.#..#
.....`, 1},
		{`.....
.....
.##..
.##..
.....`, 1},
		{`#.###
.##.#
##.##
.#.#.
.##.#`, 1},

		// 2 squares
		{`#..#
.##.
.##.
#..#`, 2},
		{`#...#
.....
..#.#
.....
#.#.#`, 2},
		{`#...#..
.......
..#...#
.......
#...#..
.......
..#...#`, 2},
		{`.##..
.##.#
.....
#.##.
..##.`, 2},

		// 5 squares
		{`#.#.#
.....
#.#.#
.....
#.#.#`, 5},

		// 30 squares
		{`#####
#####
#####
#####
#####`, 30},
	}

	for _, tt := range tests {
		got := solve1(utils.ParseInput(strings.NewReader(tt.in)))
		if got != tt.out {
			t.Errorf("\n%v: got %v, expected %v", tt.in, got, tt.out)
		}
	}

}
