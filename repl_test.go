package main

import "testing"

func TestCleanInputCases(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "HELLO",
			expected: []string{"hello"},
		},
		{
			input:    "  CATCH   PIKACHU  ",
			expected: []string{"catch", "pikachu"},
		},
		{
			input:    "   ",
			expected: []string{},
		},
	}

	for _, tc := range cases {
		result := cleanInput(tc.input)

		if len(result) != len(tc.expected) {
			t.Errorf(
				"Input %q: Expected length %d, got %d",
				tc.input,
				len(tc.expected),
				len(result),
			)
			continue
		}

		for i, word := range result {
			if word != tc.expected[i] {
				t.Errorf(
					"Input %q: Expected %q, got %q",
					tc.input,
					tc.expected[i],
					word,
				)
			}
		}
	}
}
