package main

import (
	"slices"
	"testing"
)

func TestCleanInput(t *testing.T) {
	// ...
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    " hello world ",
			expected: []string{"hello", "world"},
		},
	}
	for _, c := range cases {
		actual := cleanInput(c.input)

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if expectedWord != word {
				t.Errorf("\nactual: %s\nexpected:%s\n", word, expectedWord)
			}
		}
		if !slices.Equal(actual, c.expected) {
			t.Errorf("\nactual: %v\nexpected: %v", actual, c.expected)
		}
	}
}
