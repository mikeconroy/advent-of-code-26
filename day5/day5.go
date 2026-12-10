package day5

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/mikeconroy/advent-of-code-26/utils"
)

func Run() (string, string) {
	input := utils.ReadFileIntoSlice("day5/input")
	return part1(input), part2(input)
}

func getAppendFunc(appendedValue int) func(int) int {
	return func(initialValue int) int {
		return (initialValue * 10) + appendedValue
	}
}

func getMultiplyFunc(multiplyBy int) func(int) int {
	return func(initialValue int) int {
		return initialValue * multiplyBy
	}
}

func getDivideFunc(divideBy int) func(int) int {
	return func(initialValue int) int {
		return initialValue / divideBy
	}
}

func getReplaceFunc(a, b int) func(int) int {
	return func(initialValue int) int {
		aS := strconv.Itoa(a)
		bS := strconv.Itoa(b)
		newValS := strconv.Itoa(initialValue)
		newVal, _ := strconv.Atoi(strings.ReplaceAll(newValS, aS, bS))
		return newVal
	}
}

var isOct = false

// If it's already an Octal we convert back to base 10
func convertOct(initialValue int) int {
	newVal := 0
	base := 1
	if isOct {
		octVal := initialValue
		for octVal > 0 {
			lastDigit := octVal % 10
			newVal += lastDigit * base
			octVal /= 10
			base *= 8
		}
	} else {
		quotient := initialValue
		vals := make([]int, 0)
		for quotient > 0 {
			vals = append(vals, quotient%8)
			quotient /= 8
		}
		for idx := len(vals); idx > 0; idx-- {
			newVal *= 10
			newVal += vals[idx-1]
		}
	}

	isOct = !isOct
	return newVal
}

func backspace(initialValue int) int {
	return initialValue / 10
}

func part1(input []string) string {

	return fmt.Sprint(0)
}

func part2(input []string) string {
	return fmt.Sprint(0)
}
