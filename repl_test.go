package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "GoLang Is COOL",
			expected: []string{"golang", "is", "cool"},
		},
		{
			input:    "        ",
			expected: []string{},
		},
		{
			input:    "",
			expected: []string{},
		},
		{
			input:    "one\ttwo\nthree\rfour",
			expected: []string{"one", "two", "three", "four"},
		},
		{
			input:    "singlewordtest",
			expected: []string{"singlewordtest"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		assert.Equal(t, len(actual), len(c.expected))
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			assert.Equal(t, word, expectedWord)
		}
	}
}
