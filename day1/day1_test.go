package day1

import (
	"testing"

	"github.com/mikeconroy/advent-of-code-26/utils"
)

func TestDay1Part1(t *testing.T) {
	input := utils.ReadFileIntoSlice("input_test")
	expected := "186276"
	result := part1(input)
	if result != expected {
		t.Fatal("Day X - Part 1 output should be", expected, "but got", result)
	}
}

func TestDay1Part2(t *testing.T) {
	input := utils.ReadFileIntoSlice("input_test")
	expected := "193050"
	result := part2(input)
	if result != expected {
		t.Fatal("Day X - Part 1 output should be", expected, "but got", result)
	}
}
