package dayX

import (
	"testing"

	"github.com/mikeconroy/advent-of-code-26/utils"
)

func TestDayXPart1(t *testing.T) {
	input := utils.ReadFileIntoSlice("input_test")
	expected := "0"
	result := part1(input)
	if result != expected {
		t.Fatal("Day X - Part 1 output should be", expected, "but got", result)
	}
}

func TestDayXPart2(t *testing.T) {
	input := utils.ReadFileIntoSlice("input_test")
	expected := "0"
	result := part2(input)
	if result != expected {
		t.Fatal("Day X - Part 2 output should be", expected, "but got", result)
	}
}
