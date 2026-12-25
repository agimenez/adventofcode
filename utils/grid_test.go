package utils_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/agimenez/adventofcode/utils"
)

// orientationNames follows the order of utils.Orientations.
var orientationNames = [8]string{
	"identity",
	"rotate90cw",
	"rotate180",
	"rotate90ccw",
	"mirrorBackslash",
	"mirrorLeftRight",
	"mirrorSlash",
	"mirrorTopBottom",
}

// gridRows returns the rows of g, top to bottom.
func gridRows(g utils.Grid) []string {
	return strings.Split(strings.TrimSuffix(g.String(), "\n"), "\n")
}

func TestGrid_Transform(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		// want[i] is the result of utils.Orientations[i].
		want [8][]string
	}{
		{
			name: "1x1",
			in:   []string{"a"},
			want: [8][]string{{"a"}, {"a"}, {"a"}, {"a"}, {"a"}, {"a"}, {"a"}, {"a"}},
		},
		{
			// Even size: the center is between cells.
			name: "2x2",
			in:   []string{"ab", "cd"},
			want: [8][]string{
				{"ab", "cd"},
				{"ca", "db"},
				{"dc", "ba"},
				{"bd", "ac"},
				{"ac", "bd"},
				{"ba", "dc"},
				{"db", "ca"},
				{"cd", "ab"},
			},
		},
		{
			// Odd size: the center is the middle cell.
			name: "3x3",
			in:   []string{"abc", "def", "ghi"},
			want: [8][]string{
				{"abc", "def", "ghi"},
				{"gda", "heb", "ifc"},
				{"ihg", "fed", "cba"},
				{"cfi", "beh", "adg"},
				{"adg", "beh", "cfi"},
				{"cba", "fed", "ihg"},
				{"ifc", "heb", "gda"},
				{"ghi", "def", "abc"},
			},
		},
		{
			name: "4x4",
			in:   []string{"abcd", "efgh", "ijkl", "mnop"},
			want: [8][]string{
				{"abcd", "efgh", "ijkl", "mnop"},
				{"miea", "njfb", "okgc", "plhd"},
				{"ponm", "lkji", "hgfe", "dcba"},
				{"dhlp", "cgko", "bfjn", "aeim"},
				{"aeim", "bfjn", "cgko", "dhlp"},
				{"dcba", "hgfe", "lkji", "ponm"},
				{"plhd", "okgc", "njfb", "miea"},
				{"mnop", "ijkl", "efgh", "abcd"},
			},
		},
	}

	for _, tt := range tests {
		for i, f := range utils.Orientations {
			t.Run(fmt.Sprintf("%s/%s", tt.name, orientationNames[i]), func(t *testing.T) {
				g := utils.NewGridFromStr(tt.in)
				got := g.Transform(f)

				if got.Width() != g.Width() || got.Height() != g.Height() {
					t.Fatalf("size = %dx%d, want %dx%d", got.Width(), got.Height(), g.Width(), g.Height())
				}
				if rows := gridRows(got); strings.Join(rows, "/") != strings.Join(tt.want[i], "/") {
					t.Errorf("Transform() = %v, want %v", rows, tt.want[i])
				}
				if rows := gridRows(g); strings.Join(rows, "/") != strings.Join(tt.in, "/") {
					t.Errorf("input changed to %v, want %v", rows, tt.in)
				}
			})
		}
	}
}

// TestGrid_Transform_Properties checks facts about the orientations that hold
// for any square grid, whatever its contents.
func TestGrid_Transform_Properties(t *testing.T) {
	inputs := [][]string{
		{"ab", "cd"},
		{"abc", "def", "ghi"},
		{"abcd", "efgh", "ijkl", "mnop"},
		{"#..", ".#.", "..."}, // a 2017 day 21 style pattern
	}
	rot := utils.Orientations[1]

	for _, in := range inputs {
		name := strings.Join(in, "/")
		g := utils.NewGridFromStr(in)

		t.Run(name+"/four quarter turns are the identity", func(t *testing.T) {
			got := g
			for range 4 {
				got = got.Transform(rot)
			}
			if got.String() != g.String() {
				t.Errorf("got %v, want %v", gridRows(got), in)
			}
		})

		t.Run(name+"/every mirror twice is the identity", func(t *testing.T) {
			for i := 4; i < 8; i++ {
				f := utils.Orientations[i]
				if got := g.Transform(f).Transform(f); got.String() != g.String() {
					t.Errorf("%s twice = %v, want %v", orientationNames[i], gridRows(got), in)
				}
			}
		})

		t.Run(name+"/clockwise then counter-clockwise is the identity", func(t *testing.T) {
			got := g.Transform(utils.Orientations[1]).Transform(utils.Orientations[3])
			if got.String() != g.String() {
				t.Errorf("got %v, want %v", gridRows(got), in)
			}
		})
	}
}

// TestGrid_Transform_AllDistinct checks that a grid with no symmetry gives 8
// different results, one per orientation.
func TestGrid_Transform_AllDistinct(t *testing.T) {
	for _, in := range [][]string{{"ab", "cd"}, {"abc", "def", "ghi"}} {
		g := utils.NewGridFromStr(in)
		seen := map[string]string{}
		for i, f := range utils.Orientations {
			s := g.Transform(f).String()
			if prev, ok := seen[s]; ok {
				t.Errorf("%v: %s and %s give the same grid %v", in, prev, orientationNames[i], gridRows(g.Transform(f)))
			}
			seen[s] = orientationNames[i]
		}
	}
}
