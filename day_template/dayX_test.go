package dayX

import (
	"testing"
)

func TestDayXPart1(t *testing.T) {
	tests := []struct {
		input    []string
		expected string
	}{
		{
			input:    []string{"ABCDEF"},
			expected: "0",
		},
	}

	for _, tt := range tests {
		result := part1(tt.input)
		if result != tt.expected {
			t.Error("Day X - Part 1 output should be", tt.expected, "but got", result)
		}
	}
}

func TestDayXPart2(t *testing.T) {
	tests := []struct {
		input    []string
		expected string
	}{
		{
			input:    []string{"ABCDEF"},
			expected: "0",
		},
	}

	for _, tt := range tests {
		result := part2(tt.input)
		if result != tt.expected {
			t.Error("Day X - Part 2 output should be", tt.expected, "but got", result)
		}
	}
}
