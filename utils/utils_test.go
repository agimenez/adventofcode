package utils

import (
	"slices"
	"strings"
	"testing"
)

func TestParseInput(t *testing.T) {
	tests := []struct {
		in   string
		want []string
	}{
		{"", []string{}},
		{"\n", []string{}},
		{"a", []string{"a"}},
		{"a\n", []string{"a"}},
		{"a\nb\nc\n", []string{"a", "b", "c"}},
		{"a\nb\nc", []string{"a", "b", "c"}},
		{"a\n\nb\n", []string{"a", "", "b"}},
		{"a\n\n", []string{"a", ""}},
	}

	for _, tt := range tests {
		got := ParseInput(strings.NewReader(tt.in))
		if !slices.Equal(got, tt.want) {
			t.Errorf("ParseInput(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
