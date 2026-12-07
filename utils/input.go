package utils

import (
	"os"
	"strings"
)

func ReadFileIntoSlice(fileName string) []string {
	data, err := os.ReadFile(fileName)
	if err != nil {
		panic(err)
	}
	trimmedData := strings.TrimRight(string(data), "\r\n")
	input := strings.Split(trimmedData, "\n")

	return input
}
