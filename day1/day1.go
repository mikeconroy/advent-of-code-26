package day1

import (
	"fmt"
	"github.com/mikeconroy/advent-of-code-26/utils"
	"strconv"
)

func Run() (string, string) {
	input := utils.ReadFileIntoSlice("day1/input")
	return part1(input), part2(input)
}

func part1(input []string) string {
	counts := make(map[string]int)
	for _, val := range input {
		currCount := counts[val]
		counts[val] = currCount + 1
	}

	oneC, twoC, threeC := 0, 0, 0
	var oneK, twoK, threeK string
	for k, v := range counts {
		if v > oneC {
			threeC = twoC
			threeK = twoK
			twoC = oneC
			twoK = oneK
			oneC = v
			oneK = k
		} else if v > twoC {
			threeC = twoC
			threeK = twoK
			twoC = v
			twoK = k
		} else if v > threeC {
			threeC = v
			threeK = k
		}
	}
	one, _ := strconv.Atoi(oneK)
	two, _ := strconv.Atoi(twoK)
	three, _ := strconv.Atoi(threeK)
	return fmt.Sprint(one * two * three)
}

func part2(input []string) string {
	counts := make(map[string]int)
	for _, val := range input {
		if val != "" {
			currCount := counts[val]
			counts[val] = currCount + 1
		}
	}

	oneC, twoC, threeC := 999999, 999999, 999999
	var oneK, twoK, threeK string
	for k, v := range counts {
		if v < oneC {
			threeC = twoC
			threeK = twoK
			twoC = oneC
			twoK = oneK
			oneC = v
			oneK = k
		} else if v < twoC {
			threeC = twoC
			threeK = twoK
			twoC = v
			twoK = k
		} else if v < threeC {
			threeC = v
			threeK = k
		}
	}
	one, _ := strconv.Atoi(oneK)
	two, _ := strconv.Atoi(twoK)
	three, _ := strconv.Atoi(threeK)
	return fmt.Sprint(one * two * three)
}
