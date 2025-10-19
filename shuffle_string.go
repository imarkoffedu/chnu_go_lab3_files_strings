package main

import (
	"math/rand"
	"strings"
)

func shuffleString(word string) string {
	runes := []rune(word)
	var shuffled strings.Builder

	for len(runes) > 0 {
		randomIndex := rand.Intn(len(runes))
		shuffled.WriteRune(runes[randomIndex])
		runes = append(runes[:randomIndex], runes[randomIndex+1:]...)
	}

	return shuffled.String()
}
