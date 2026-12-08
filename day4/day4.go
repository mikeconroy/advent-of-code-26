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
	// fmt.Println(chars)

	for i := len(chars); i <= len(barcode); i++ {
		// fmt.Println("Finding Instructions for", chars, i)

		if findValidInstruction(chars, make([]rune, i), 0, i, barcode) {
			return i
		}
	}
	fmt.Println("ERROR - NO VALID INSTRUCTION FOUND FOR BARCODE:", barcode, "WITH CHARS:", cSet)
	return 0
}

// This is repeatedly checking similar permutations at each depth.
// Can be optimised by removing early permutations that are not possible.
// e.g. For Barcode "?rvo??"
// The instruction can never start "rv": r will appear every 2 chars (length of instruction).
// "rxrxrxr" != "XXvXXX" - We can validate this before continuing into further permutations.
// "????rvor?"
// rvo - Each letter repeats every 3 times.
// rvorvorvo
// rvor - No need to check these permutations either where the pattern repeats.
// However - rvoro is a valid permutation.

// if our maxLength is 18 we can pre-calculate whether a permutation may be valid before we reach 18 chars.
// Check currChar at barcode every idx*18 chars
// E.g. if idx == 0 then check barcode[0], barcode[18], barcode[36]...
//
//	if any of these are not valid then currChar cannot go at idx 0 and there is no point checking further permutations on this char.
//	This info can also be cached from earlier runs so it isn't re-checked at every depth.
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
			if charIsValidAt(barcode, c, idx, maxLength) {
				newInstruction := curInstruction
				newInstruction[idx] = c
				if findValidInstruction(cSet, newInstruction, idx+1, maxLength, barcode) {
					return true
				}
			}
		}
	}
	return false
}

func charIsValidAt(barcode string, c rune, pos int, repeatsEvery int) bool {
	// fmt.Println(barcode, string(c), pos, repeatsEvery)
	newPos := pos
	for newPos < len(barcode) {
		barcodeChar := rune(barcode[newPos])
		if barcodeChar != '?' && barcodeChar != c {
			return false
		}
		newPos += repeatsEvery
	}
	return true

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
