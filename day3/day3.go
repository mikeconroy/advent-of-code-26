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

type Point struct {
	x, y int
}

type Grid map[Point]bool

func part2(input []string) string {
	squaresFound := 0
	g := make(Grid)
	toCheck := make(Grid)
	for y := 0; y < len(input); y++ {
		for x := 0; x < len(input[y]); x++ {
			if input[y][x] == '#' {
				g[Point{x, y}] = true
				toCheck[Point{x, y}] = true
			}
		}
	}

	// Loop round each point (p1) and then loop round remaining points to find p2.
	// Calculate the distance between p1 & p2 and work out where p3 & p4 would be to form a square.
	// If p3 & p4 exist then we have found a square.
	for p1, _ := range g {
		delete(toCheck, p1)
		for p2 := range toCheck {
			xDist := p2.x - p1.x
			yDist := p2.y - p1.y
			p3 := Point{p2.x + yDist, p2.y - xDist}
			p4 := Point{p3.x - xDist, p3.y - yDist}
			// Check p3 & p4 are valid points
			if toCheck[p3] && toCheck[p4] {
				squaresFound++
			}
		}
	}
	return fmt.Sprint(squaresFound)
}
