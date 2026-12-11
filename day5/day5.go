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

func convertOct(initialValue int) int {
	newVal := 0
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

	return newVal
}

func backspace(initialValue int) int {
	return initialValue / 10
}

type button func(int) int

func parseButtons(input string) []button {
	btnS := strings.Split(input, " ")
	buttons := make([]button, len(btnS))

	for i, s := range btnS {
		var fun button
		if strings.Contains(s, "oct") {
			fun = convertOct
		} else if strings.Contains(s, "bksp") {
			fun = backspace
		} else if strings.Contains(s, "*") {
			multiplyBy := int(s[2]) - 48
			fun = getMultiplyFunc(multiplyBy)
		} else if strings.Contains(s, "/") {
			divideBy := int(s[2]) - 48
			fun = getDivideFunc(divideBy)
		} else if strings.Contains(s, "->") {
			a := int(s[1]) - 48
			b := int(s[4]) - 48
			fun = getReplaceFunc(a, b)
		} else {
			val := int(s[1]) - 48
			fun = getAppendFunc(val)
		}
		buttons[i] = fun
	}
	return buttons
}

func part1(input []string) string {
	buttons := parseButtons(input[0])
	possibleVals := make(map[int]bool)
	// 3 Button Presses
	for _, press1 := range buttons {
		press1Result := press1(0)
		for _, press2 := range buttons {
			press2Result := press2(press1Result)
			for _, press3 := range buttons {
				display := press3(press2Result)
				possibleVals[display] = true
			}
		}
	}

	result := 0
	for k := range possibleVals {
		result += k
	}
	return fmt.Sprint(result)
}

func part2(input []string) string {
	buttons := parseButtons(input[0])
	vals := make(map[int]bool)
	vals[0] = true
	valsToCheck := make([]int, 1)
	valsToCheck[0] = 0
	for len(valsToCheck) > 0 {
		display := valsToCheck[0]
		for _, button := range buttons {
			newVal := button(display)
			if newVal < 10000 {
				if vals[newVal] {
					continue
				} else {
					valsToCheck = append(valsToCheck, newVal)
					vals[newVal] = true
				}
			}
		}
		valsToCheck = valsToCheck[1:]
	}
	result := 0
	for val := range vals {
		result += val
	}
	return fmt.Sprint(result)
}
