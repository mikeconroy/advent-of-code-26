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

	chars := make([]string, len(cSet))
	idx := 0
	for c, _ := range cSet {
		chars[idx] = c
		idx++
	}

	for i := len(chars); i <= len(barcode); i++ {
		fmt.Println("Getting Permutations for", cSet, i)
		if getPermutations(chars, "", i, barcode) {
			fmt.Println("Instruction found for", barcode, i)
			return i
		}
	}
	fmt.Println("ERROR - NO VALID INSTRUCTION FOUND FOR BARCODE:", barcode, "WITH CHARS:", cSet)
	return 0
}

func getPermutations(cSet []string, curString string, maxLength int, barcode string) bool {
	// fmt.Println("getPermutations", barcode, curString, len(curString), maxLength)

	if len(curString) == maxLength {
		if isValidInstruction(barcode, curString) {
			return true
		}
		return false
	}

	if barcode[len(curString)] != '?' {
		newString := curString + string(barcode[len(curString)])
		// fmt.Println(newString)
		if getPermutations(cSet, newString, maxLength, barcode) {
			return true
		}
	} else {
		for _, c := range cSet {
			newString := curString + c
			if getPermutations(cSet, newString, maxLength, barcode) {
				return true
			}
		}
	}
	return false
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
	giantBarcode := ""
	for _, barcode := range input {
		giantBarcode += barcode
	}
	result := getMinimumInstructions(giantBarcode)
	return fmt.Sprint(result)
}
