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
	if len(cSet) <= 1 {
		return 1
	}

	chars := make([]rune, len(cSet))
	idx := 0
	for c, _ := range cSet {
		chars[idx] = rune(c[0])
		idx++
	}
	fmt.Println(chars)

	for i := len(chars); i <= len(barcode); i++ {
		fmt.Println("Getting Permutations for", chars, i)

		if findValidInstruction(chars, make([]rune, i), 0, i, barcode) {
			fmt.Println("Instruction found for", barcode, i)
			return i
		}
	}
	fmt.Println("ERROR - NO VALID INSTRUCTION FOUND FOR BARCODE:", barcode, "WITH CHARS:", cSet)
	return 0
}

func findValidInstruction(cSet []rune, curInstruction []rune, idx, maxLength int, barcode string) bool {
	// fmt.Println("getPermutations", barcode, curInstruction, idx, maxLength)
	if idx == maxLength {
		// fmt.Println("VALIDATING INSTRUCTION:", curInstruction, idx, maxLength)
		if isValidInstruction(barcode, curInstruction) {
			return true
		}
		return false
	}

	if barcode[idx] != '?' {
		newInstruction := curInstruction
		newInstruction[idx] = rune(barcode[idx])
		if findValidInstruction(cSet, newInstruction, idx+1, maxLength, barcode) {
			return true
		}
	} else {
		for _, c := range cSet {
			newInstruction := curInstruction
			newInstruction[idx] = rune(c)
			// fmt.Println(curInstruction, newInstruction)
			if findValidInstruction(cSet, newInstruction, idx+1, maxLength, barcode) {
				return true
			}
		}
	}
	return false
}

func isValidInstruction(barcode string, instruction []rune) bool {
	lenInst := len(instruction)
	for i, c := range barcode {
		if c == '?' {
			continue
		}
		if instruction[i%lenInst] != c {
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
