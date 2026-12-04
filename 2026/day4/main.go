package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input

var data string

func Matches(pattern []rune, barcode []rune) bool {
	for len(barcode) > 0 {
		take := min(len(pattern), len(barcode))
		slice := barcode[0:take]
		barcode = barcode[take:]

		for i := range take {
			if pattern[i] != '?' && slice[i] != '?' && pattern[i] != slice[i] {
				return false
			}

			if pattern[i] == '?' && slice[i] != '?' {
				// A char takes the wildcard, must match in subsequent iterations.
				pattern[i] = slice[i]
			}
		}
	}

	return true
}

func FewestInstructionsToGenerate(barcode string) int {
	for i := range len(barcode) {
		pattern := barcode[:i+1]

		if Matches([]rune(pattern), []rune(barcode)) {
			return i + 1
		}
	}

	return 0
}

func main() {
	total := 0
	for barcode := range strings.SplitSeq(data, "\n") {
		total += FewestInstructionsToGenerate(barcode)
	}

	fmt.Println("Part 1:", total)

	barcode := strings.ReplaceAll(data, "\n", "")
	fmt.Println("Part 2:", FewestInstructionsToGenerate(barcode))
}
