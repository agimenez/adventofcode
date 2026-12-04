package main

import (
	"strings"
	"testing"

	. "github.com/agimenez/adventofcode/utils"
)

func TestMain(t *testing.T) {
	tests := []struct {
		in  string
		out int
	}{
		{`rgbrgbrgbr`, 3},
		{"?rv", 2},
		{"o??v???y", 5},
		{"??bg?v??", 4},
		{"??b?????", 1},
		{"???", 1},
	}

	for _, tt := range tests {
		got := solve1(ParseInput(strings.NewReader(tt.in)))
		if got != tt.out {
			t.Errorf("Test (%v): got %v, expected %v", tt.in, got, tt.out)
		}
	}

}
