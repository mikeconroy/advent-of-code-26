package day4

import (
	"fmt"

	"github.com/mikeconroy/advent-of-code-26/utils"
)

func Run() (string, string) {
	input := utils.ReadFileIntoSlice("day4/input")
	return part1(input), part2(input)
}

func getMinimumInstructions(barcode string) int {
	cSet := make(map[string]bool)
	for _, c := range barcode {
		if c != '?' {
			cSet[string(c)] = true
		}
	}
	if len(cSet) == 0 || len(cSet) == 1 {
		return 1
	}

	for i := len(cSet); i <= len(barcode); i++ {
		perms := make([]string, 0)
		perms = getPermutations(cSet, "", i, perms)
		for _, instruction := range perms {
			if isValidInstruction(barcode, instruction) {
				return i
			}
		}
	}
	fmt.Println("ERROR - NO VALID INSTRUCTION FOUND FOR BARCODE:", barcode, "WITH CHARS:", cSet)
	return 0
}

func getPermutations(cSet map[string]bool, curString string, maxLength int, perms []string) []string {
	if len(curString) == maxLength {
		perms = append(perms, curString)
		return perms
	}

	for c := range cSet {
		newString := curString + c
		// perms = append(getPermutations(cSet, newString, maxLength, perms))
		perms = getPermutations(cSet, newString, maxLength, perms)

	}
	return perms
}

func isValidInstruction(barcode, instruction string) bool {
	lenInst := len(instruction)
	for i, c := range barcode {
		if c == '?' {
			continue
		}
		if rune(instruction[i%lenInst]) != c {
			return false
		}
	}
	return true
}

func part1(input []string) string {
	totalInstructions := 0
	for _, barcode := range input {
		totalInstructions += getMinimumInstructions(barcode)
	}
	return fmt.Sprint(totalInstructions)
}

func part2(input []string) string {
	return fmt.Sprint(0)
}
