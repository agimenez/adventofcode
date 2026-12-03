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
		{`test`, 0},
	}

	for _, tt := range tests {
		got := solve1(ParseInput(strings.NewReader(tt.in)))
		if got != tt.out {
			t.Errorf("Test (%v): got %v, expected %v", tt.in, got, tt.out)
		}
	}

}
