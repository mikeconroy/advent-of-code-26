package day2

import (
	"testing"
)

func TestDay2Part1(t *testing.T) {
	input := []string{"roygbv"}
	expected := "11"
	result := part1(input)
	if result != expected {
		t.Fatal("Day 2 - Part 1 output should be", expected, "but got", result, "for roygbv")
	}

	input[0] = "vbgyor"
	expected = "30"
	result = part1(input)
	if result != expected {
		t.Fatal("Day 2 - Part 1 output should be", expected, "but got", result, "for vbgyor")
	}

	input[0] = "vvvvvv"
	expected = "35"
	result = part1(input)
	if result != expected {
		t.Fatal("Day 2 - Part 1 output should be", expected, "but got", result, "for vvvvvv")
	}
}

func TestDay2Part2(t *testing.T) {
	input := []string{"rybryb"}
	expected := "32"
	result := part2(input)
	if result != expected {
		t.Fatal("Day 2 - Part 2 output should be", expected, "but got", result, "for rybryb")
	}

	input = []string{"vrvbvg"}
	expected = "33"
	result = part2(input)
	if result != expected {
		t.Fatal("Day 2 - Part 2 output should be", expected, "but got", result, "for vrvbvg")
	}

	input = []string{"groovyyoyo"}
	expected = "55"
	result = part2(input)
	if result != expected {
		t.Fatal("Day 2 - Part 2 output should be", expected, "but got", result, "for groovyyoyo")
	}

	input = []string{"roygbvroygbvroygbv"}
	expected = "103"
	result = part2(input)
	if result != expected {
		t.Fatal("Day 2 - Part 2 output should be", expected, "but got", result, "for roygbvroygbvroygbv")
	}
}
