package main

import (
	"testing"
)

// All tests go inside TestXXX functions that take a *testing.T argument
func TestCleanInput(t *testing.T) {
	// Create slice of test case structs:
	cases := []struct {
		input string
		expected []string
	}{
		{
			input: "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		// add more cases here
		{
			input: "Charmander Bulbasaur PIKACHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
	}
	// Then loop over cases and run the tests
	for _, c := range cases {
		actual := cleanInput(c.input)
		// Check the length of the actual slice against the expected slice
		// if they don't match, use t.Errorf to print an error message
		// and fail the test
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			// check each word in the slice
			if word != expectedWord {
				t.Errorf("error: word != expected")
			}
			// if they don't match, use t.Errorf to print an err msg
			// and fail the test
		}
	}
}

