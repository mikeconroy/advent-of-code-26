package day4

import (
	"testing"
)

func TestDay4GetMinimumInstructions(t *testing.T) {
	tests := []struct {
		barcode     string
		instruction []rune
		expected    bool
	}{
		{
			barcode:     "rgbrgbrgb",
			instruction: []rune{'r', 'g', 'b'},
			expected:    true,
		},
		{
			barcode:     "rgbrgbrgb",
			instruction: []rune{'r'},
			expected:    false,
		},
		{
			barcode:     "o??v???y",
			instruction: []rune{'o', 'v', 'y', 'v', 'o'},
			expected:    true,
		},
		{
			barcode:     "o??v???y",
			instruction: []rune{'o', 'v', 'y'},
			expected:    false,
		},
		{
			barcode:     "bo",
			instruction: []rune{'b', 'o'},
			expected:    true,
		},
	}
	for _, tt := range tests {
		result := isValidInstruction(tt.barcode, tt.instruction)
		if result != tt.expected {
			t.Error("Day 4 - isValidInstruction failed. Barcode:", tt.barcode, "Instruction:", tt.instruction, "Expected:", tt.expected, "Result:", result)
		}
	}

}

func TestDay4Part1(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{
			input:    "rgbrgbrgbr",
			expected: 3,
		}, {
			input:    "?rv",
			expected: 2,
		}, {
			input:    "o??v???y",
			expected: 5,
		}, {
			input:    "??bg?v??",
			expected: 4,
		}, {
			input:    "??b?????",
			expected: 1,
		}, {
			input:    "???",
			expected: 1,
		},
		{
			input:    "bo",
			expected: 2,
		},
	}

	for _, tt := range tests {
		result := getMinimumInstructions(tt.input)
		if result != tt.expected {
			t.Error("Day 4 - getMinimumInstructions output should be", tt.expected, "but got", result, "for input", tt.input)
		}
	}

	expected := "16"
	input := []string{"rgbrgbrgbr", "?rv", "o??v???y", "??bg?v??", "??b?????", "???"}
	result := part1(input)
	if result != expected {
		t.Error("Day 4 - Part 1 output should be", expected, "but got", result, "for input", input)
	}
}

func TestDay4Part2(t *testing.T) {
	tests := []struct {
		input    []string
		expected string
	}{
		{
			input:    []string{"rro??", "?g", "?g???", "??r?????", "??g?", "??", "yy?v?o", "???v", "b?g??", "?y??v?or", "????r?o", "??", "?????", "?r??v?r"},
			expected: "16",
		},
	}

	for _, tt := range tests {
		result := part2(tt.input)
		if result != tt.expected {
			t.Error("Day 4 - Part 2 output should be", tt.expected, "but got", result)
		}
	}
}
