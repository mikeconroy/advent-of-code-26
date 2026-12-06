package day3

import (
	"fmt"

	"github.com/mikeconroy/advent-of-code-26/utils"
)

func Run() (string, string) {
	input := utils.ReadFileIntoSlice("day3/input")
	return part1(input), part2(input)
}

func part1(input []string) string {
	squaresFound := 0
	// y = row: input[y]
	// x = char on row input[y][x]
	// No need to check for squares on last row
	for y := 0; y < len(input)-1; y++ {
		for x := 0; x < len(input[y])-1; x++ {
			if input[y][x] == '#' {
				x2 := x + 1
				y2 := y + 1
				for y2 < len(input) && x2 < len(input[y2]) {
					if input[y2][x2] == '#' {
						if input[y][x2] == '#' {
							if input[y2][x] == '#' {
								squaresFound++
							}
						}
					}
					y2++
					x2++
				}
			}
		}
	}

	return fmt.Sprint(squaresFound)
}

func part2(input []string) string {
	return fmt.Sprint(0)
}
