package main

import (
	"strings"
	"unicode"
)

func splitStringByCommaAndSpace(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || unicode.IsSpace(r)
	})
}
