package main

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "whiteSpace",
			input:    "  hello world  ",
			expected: []string{"hello", "world"},
		},
		{
			name:     "symbols",
			input:    "fran ]] testing",
			expected: []string{"fran", "]]", "testing"},
		},
		{
			name:     "middleWhiteSpace",
			input:    "whitespaces in      the middle   ",
			expected: []string{"whitespaces", "in", "the", "middle"},
		},
		{
			name:     "just one string",
			input:    "i i i i i i i i   ii",
			expected: []string{"i", "i", "i", "i", "i", "i", "i", "i", "ii"},
		},
		{
			name:     "stringOnly",
			input:    "stRINg",
			expected: []string{"string"},
		},
		{
			name:     "charOnly",
			input:    "b",
			expected: []string{"b"},
		},
		{
			name:     "trailingSingleChar",
			input:    "hello b",
			expected: []string{"hello", "b"},
		},
		{
			name:     "allSpaces",
			input:    "     ",
			expected: nil,
		},
		{
			name:     "twoCharsAtEnd",
			input:    "hello GG",
			expected: []string{"hello", "gg"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			actual := cleanInput(c.input)
			if diff := cmp.Diff(c.expected, actual); diff != "" {
				t.Errorf("case(%s) mismatch (-want +got):\n%s", c.name, diff)
			}
			if len(actual) != len(c.expected) {
				t.Errorf("case(%s) len = %d, want %d", c.name, len(actual), len(c.expected))
			}
		})
	}
}
