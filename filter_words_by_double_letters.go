package main

func filterWordsByDoubleLetters(words []string) []string {
	var filtered []string

	for _, word := range words {
		if checkHasDoubleLetters(word) {
			filtered = append(filtered, word)
		}
	}

	return filtered
}

func checkHasDoubleLetters(word string) bool {
	for i := 0; i < len(word)-1; i++ {
		if word[i] == word[i+1] {
			return true
		}
	}
	return false
}
