package day2

import (
	"fmt"

	"github.com/mikeconroy/advent-of-code-26/utils"
)

func Run() (string, string) {
	input := utils.ReadFileIntoSlice("day2/input")
	return part1(input), part2(input)
}

var pattern = "roygbv"

func part1(input []string) string {
	program := input[0]
	totalMoveCount := 0

	for _, c := range program {
		totalMoveCount += 1
		for rune(pattern[totalMoveCount%len(pattern)]) != c {
			totalMoveCount += 1
		}
	}
	return fmt.Sprint(totalMoveCount)
}

func part2(input []string) string {
	totalMoveCount := 0
	instCounts := make(map[rune]int)
	instsLeft := len(input[0])

	for _, c := range input[0] {
		count := instCounts[c]
		instCounts[c] = count + 1
	}

	for instsLeft > 0 {
		for i := len(pattern); i > 0; i-- {
			count := instCounts[rune(pattern[(totalMoveCount+i)%len(pattern)])]
			if count > 0 {
				// Could be optimised slightly by doing count*6 when already on the colour.
				totalMoveCount += i
				instsLeft -= 1
				instCounts[rune(pattern[totalMoveCount%len(pattern)])] -= 1
				break
			}
		}
	}
	return fmt.Sprint(totalMoveCount)
}
