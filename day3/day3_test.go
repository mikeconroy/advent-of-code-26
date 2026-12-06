package day3

import (
	"testing"
)

func TestDay3Part1(t *testing.T) {
	tests := []struct {
		input    []string
		expected string
	}{
		{
			input:    []string{"#####", "#####", "#####", "#####", "#####"},
			expected: "30",
		},
		{
			input:    []string{"#.#.#", ".....", "#.#.#", ".....", "#.#.#"},
			expected: "5",
		},
	}

	for _, tt := range tests {
		result := part1(tt.input)
		if result != tt.expected {
			t.Error("Day 3 - Part 1 output should be", tt.expected, "but got", result)
		}
	}
}

func TestDay3Part2(t *testing.T) {

	tests := []struct {
		input    []string
		expected string
	}{
		{
			input:    []string{"....#..", ".......", "#......", ".......", "......#", ".......", "..#...."},
			expected: "1",
		},
		{
			input:    []string{"#######", "#######", "#######", "#######", "#######", "#######", "#######"},
			expected: "196",
		},
		{
			input:    []string{"#.###", ".##.#", "##.##", ".#.#.", ".##.#"},
			expected: "5",
		},
	}

	for _, tt := range tests {
		result := part2(tt.input)
		if result != tt.expected {
			t.Error("Day 3 - Part 2 output should be", tt.expected, "but got", result)
		}
	}

}
