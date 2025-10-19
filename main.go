package main

import (
	"os"
	"strings"
)

func splitAndFilterLines(lines []string) [][]string {
	var result [][]string

	for _, line := range lines {
		parts := splitStringByCommaAndSpace(line)
		splitLine := filterWordsByDoubleLetters(parts)
		filteredLine := filterWordsByDoubleLetters(splitLine)
		result = append(result, filteredLine)
	}

	return result
}

func processMatrix(matrix [][]string) [][]string {
	var result [][]string

	for _, row := range matrix {
		var processedRow []string
		for _, word := range row {
			processedWord := replaceDoubleLettersWithPlus(word)
			shuffledWord := shuffleString(processedWord)
			processedRow = append(processedRow, shuffledWord)
		}
		result = append(result, processedRow)
	}

	return result
}

func combineMatrixLinesWithHyphensAndNewlines(matrix [][]string) string {
	var result []string

	for _, row := range matrix {
		combinedRow := strings.Join(row, "-")
		result = append(result, combinedRow)
	}

	return strings.Join(result, "\n")
}

func main() {
	bs, err := os.ReadFile("input.txt")

	if err != nil {
		panic(err)
	}

	splitBSByLines := strings.Split(string(bs), "\n")

	splitAndFilteredBSMatrix := splitAndFilterLines(splitBSByLines)
	processedBSMatrix := processMatrix(splitAndFilteredBSMatrix)
	combined := combineMatrixLinesWithHyphensAndNewlines(processedBSMatrix)

	err = os.WriteFile("output.txt", []byte(combined), 0644)
	if err != nil {
		panic(err)
	}
}
