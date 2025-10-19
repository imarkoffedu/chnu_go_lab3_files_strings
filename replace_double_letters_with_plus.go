package main

import "strings"

func replaceDoubleLettersWithPlus(word string) string {
	var result strings.Builder
	i := 0

	for i < len(word) {
		if checkIsNextDoubleLetter(word, i) {
			result.WriteByte('+')
			i += 2
		} else {
			result.WriteByte(word[i])
			i++
		}
	}

	return result.String()
}

func checkIsNextDoubleLetter(word string, index int) bool {
	if index < len(word)-1 && word[index] == word[index+1] {
		return true
	}
	return false
}
