package utils_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/agimenez/adventofcode/utils"
)

func TestRange_MergeContiguous(t *testing.T) {
	tests := []struct {
		// Named input parameters for receiver constructor.
		in string
		// Named input parameters for target function.
		in2   string
		want  string
		want2 bool
	}{
		// Overlapping/fully contained or contiguous
		{"0-2", "3-5", "0-5", true},
		{"0-2", "2-5", "0-5", true},
		{"8-17", "12-35", "8-35", true},
		{"7-17", "9-12", "7-17", true},

		// Not overlapping or contigouous
		{"0-3", "5-10", "0-3", false},
		{"0-3", "5-5", "0-3", false},
		{"3-3", "5-5", "3-3", false},
	}
	for _, tt := range tests {
		name := fmt.Sprintf("%s_%s", tt.in, tt.in2)
		t.Run(name, func(t *testing.T) {
			r := utils.NewRange(tt.in)
			r2 := utils.NewRange(tt.in2)
			m, got2 := r.MergeContiguous(r2)
			got := m.String()

			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Errorf("MergeContiguous() = %v, want %v", got, tt.want)
			}
			if got2 != tt.want2 {
				t.Errorf("MergeContiguous() = %v, want %v", got2, tt.want2)
			}
		})
	}
}

func TestNewRangeFromInt(t *testing.T) {
	tests := []struct {
		a, b int
		want string
	}{
		{1, 5, "1-5"},
		{5, 1, "1-5"}, // order is normalised
		{3, 3, "3-3"},
		{-4, 2, "-4-2"},
		{2, -4, "-4-2"},
	}
	for _, tt := range tests {
		name := fmt.Sprintf("%d_%d", tt.a, tt.b)
		t.Run(name, func(t *testing.T) {
			if got := utils.NewRangeFromInt(tt.a, tt.b).String(); got != tt.want {
				t.Errorf("NewRangeFromInt(%d, %d) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestRange_Shift(t *testing.T) {
	tests := []struct {
		in     string
		offset int
		want   string
	}{
		{"1-5", 0, "1-5"},
		{"1-5", 10, "11-15"},
		{"1-5", -3, "-2-2"},
		{"7-7", 2, "9-9"},
		{"2385-2385", -359, "2026-2026"},
	}
	for _, tt := range tests {
		name := fmt.Sprintf("%s_%d", tt.in, tt.offset)
		t.Run(name, func(t *testing.T) {
			r := utils.NewRange(tt.in)
			got := r.Shift(tt.offset)
			if got.String() != tt.want {
				t.Errorf("Shift(%d) = %v, want %v", tt.offset, got, tt.want)
			}
			if got.NumValues() != r.NumValues() {
				t.Errorf("Shift(%d) changed the size: %d, want %d", tt.offset, got.NumValues(), r.NumValues())
			}
		})
	}
}

func TestRange_SubtractFrom(t *testing.T) {
	tests := []struct {
		in   string
		n    int
		want string
	}{
		{"1-5", 10, "5-9"}, // 10-5, 10-1: the ends swap
		{"1-5", 0, "-5--1"},
		{"7-7", 10, "3-3"},
		{"2384-2385", 4769, "2384-2385"}, // symmetric around n/2
		{"0-4", 4, "0-4"},
	}
	for _, tt := range tests {
		name := fmt.Sprintf("%s_%d", tt.in, tt.n)
		t.Run(name, func(t *testing.T) {
			r := utils.NewRange(tt.in)
			got := r.SubtractFrom(tt.n)
			if got.String() != tt.want {
				t.Errorf("SubtractFrom(%d) = %v, want %v", tt.n, got, tt.want)
			}
			if got.NumValues() != r.NumValues() {
				t.Errorf("SubtractFrom(%d) changed the size: %d, want %d", tt.n, got.NumValues(), r.NumValues())
			}
			// n - (n - v) = v: applying it twice gives the original range back
			if back := got.SubtractFrom(tt.n); back != r {
				t.Errorf("SubtractFrom(%d) twice = %v, want %v", tt.n, back, r)
			}
		})
	}
}

// keepCase is shared by the KeepBelowIncluding and KeepAboveIncluding tests.
// When ok is false the range is empty and want is not checked.
type keepCase struct {
	in   string
	y    int
	want string
	ok   bool
}

func TestRange_KeepBelowIncluding(t *testing.T) {
	tests := []keepCase{
		{"1-5", 10, "1-5", true}, // y above the range: all of it
		{"1-5", 5, "1-5", true},  // y on max: included
		{"1-5", 3, "1-3", true},  // y inside: cut the top
		{"1-5", 1, "1-1", true},  // y on min: one value left
		{"1-5", 0, "", false},    // y below the range: empty
		{"7-7", 7, "7-7", true},
		{"7-7", 6, "", false},
		{"0-4", -2, "", false},
		// From the 2026/11 example, line 8 skipped: `acc > 2380` fails up to 2380
		{"2380-2381", 2380, "2380-2380", true},
		{"2384-2385", 2380, "", false},
	}
	for _, tt := range tests {
		name := fmt.Sprintf("%s_%d", tt.in, tt.y)
		t.Run(name, func(t *testing.T) {
			got, ok := utils.NewRange(tt.in).KeepBelowIncluding(tt.y)
			if ok != tt.ok {
				t.Fatalf("KeepBelowIncluding(%d) ok = %v, want %v (range %v)", tt.y, ok, tt.ok, got)
			}
			if ok && got.String() != tt.want {
				t.Errorf("KeepBelowIncluding(%d) = %v, want %v", tt.y, got, tt.want)
			}
		})
	}
}

func TestRange_KeepAboveIncluding(t *testing.T) {
	tests := []keepCase{
		{"1-5", 0, "1-5", true}, // y below the range: all of it
		{"1-5", 1, "1-5", true}, // y on min: included
		{"1-5", 3, "3-5", true}, // y inside: cut the bottom
		{"1-5", 5, "5-5", true}, // y on max: one value left
		{"1-5", 6, "", false},   // y above the range: empty
		{"7-7", 7, "7-7", true},
		{"7-7", 8, "", false},
		{"0-4", -2, "0-4", true},
		// From the 2026/11 example, line 8 ran: `acc > 2380` holds from 2381 up
		{"2379-2380", 2381, "", false},
		{"2383-2384", 2381, "2383-2384", true},
	}
	for _, tt := range tests {
		name := fmt.Sprintf("%s_%d", tt.in, tt.y)
		t.Run(name, func(t *testing.T) {
			got, ok := utils.NewRange(tt.in).KeepAboveIncluding(tt.y)
			if ok != tt.ok {
				t.Fatalf("KeepAboveIncluding(%d) ok = %v, want %v (range %v)", tt.y, ok, tt.ok, got)
			}
			if ok && got.String() != tt.want {
				t.Errorf("KeepAboveIncluding(%d) = %v, want %v", tt.y, got, tt.want)
			}
		})
	}
}

func TestMergeRanges(t *testing.T) {
	r := utils.NewRangeFromInt
	tests := []struct {
		name string
		in   []utils.Range
		want string
	}{
		{"nil", nil, ""},
		{"empty", []utils.Range{}, ""},
		{"one", []utils.Range{r(3, 7)}, "3-7"},
		{"touching", []utils.Range{r(1, 2), r(3, 4)}, "1-4"},
		{"overlapping", []utils.Range{r(1, 5), r(3, 8)}, "1-8"},
		{"contained", []utils.Range{r(1, 10), r(3, 4)}, "1-10"},
		{"same", []utils.Range{r(2, 2), r(2, 2)}, "2-2"},
		{"gap", []utils.Range{r(1, 2), r(4, 5)}, "1-2 4-5"},
		{"unsorted", []utils.Range{r(5, 6), r(1, 2), r(3, 4)}, "1-6"},
		{"chain into one", []utils.Range{r(1, 3), r(2, 6), r(7, 7), r(8, 9)}, "1-9"},
		{"mixed", []utils.Range{r(10, 12), r(-5, 9), r(20, 25), r(13, 13), r(30, 30)}, "-5-13 20-25 30-30"},
		// From 2026/11 example, before line 5: 1553-1554 and 1555-1556 touch
		{"aoc", []utils.Range{r(1561, 1562), r(1553, 1554), r(1544, 1544), r(1555, 1556)}, "1544-1544 1553-1556 1561-1562"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := slices.Clone(tt.in)

			got := utils.MergeRanges(tt.in)

			if got == nil {
				t.Fatal("MergeRanges() = nil, want a non-nil slice")
			}
			parts := []string{}
			for _, g := range got {
				parts = append(parts, g.String())
			}
			if s := strings.Join(parts, " "); s != tt.want {
				t.Errorf("MergeRanges(%v) = %q, want %q", tt.in, s, tt.want)
			}
			if !slices.Equal(in, tt.in) {
				t.Errorf("MergeRanges changed its input: %v, was %v", tt.in, in)
			}
		})
	}
}
