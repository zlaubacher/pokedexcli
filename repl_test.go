package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "   hello   world   ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "Hello WoRld",
			expected: []string{"hello", "world"},
		},
		{
			input:    "",
			expected: []string{},
		},
		{
			input:    "   ",
			expected: []string{},
		},
	}
	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("expected %d words, got %d for input %q", len(c.expected), len(actual), c.input)
			continue
		}

		for i := range actual {
			if actual[i] != c.expected[i] {
				t.Errorf("Word mismatch. Expected %q at index %d for input %q, but got %q", c.expected[i], i, c.input, actual[i])
			}
		}
	}
}
