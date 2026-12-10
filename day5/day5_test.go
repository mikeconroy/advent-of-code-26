package day5

import (
	"testing"
)

func TestDay5ConvertOct(t *testing.T) {
	input := 7562
	expected := 16612
	result := convertOct(input)

	if result != expected {
		t.Error("Day 5 - convertOct returned the wrong value. Expected", expected, "but got", result)
	}

	input = 16612
	expected = 7562
	result = convertOct(input)

	if result != expected {
		t.Error("Day 5 - convertOct (back to base 10) returned the wrong value. Expected", expected, "but got", result)
	}
}

func TestDay5Part1(t *testing.T) {
	tests := []struct {
		input    []string
		expected string
	}{
		{
			input:    []string{"[9] [*9] [/2] [1->9] [oct] [bksp]"},
			expected: "4268",
		},
	}

	for _, tt := range tests {
		result := part1(tt.input)
		if result != tt.expected {
			t.Error("Day 5 - Part 1 output should be", tt.expected, "but got", result)
		}
	}
}

func TestDay5Part2(t *testing.T) {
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
			t.Error("Day 5 - Part 2 output should be", tt.expected, "but got", result)
		}
	}
}
