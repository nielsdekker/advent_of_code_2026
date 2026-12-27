package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	s := bufio.NewScanner(os.Stdin)
	total := 0
	asOneLine := ""

	for s.Scan() {
		n := numInstructions(s.Text())
		total += n
		asOneLine += s.Text()
	}

	fmt.Printf("Total: %d\n", total)
	fmt.Printf("As one line: %d\n", numInstructions(asOneLine))
}

func numInstructions(line string) int {
	for i := range len(line) {
		pattern := line[0:i]
		pattern = fillInBlanks(line, pattern)
		if isRepeating(line, pattern) {
			return i
		}
	}

	// Geen repeating pattern gevonden. Kortom het pattern is de hele regel
	return len(line)
}

func fillInBlanks(line string, pattern string) string {
	// Gegeven een pattern vult dit alle ? in als waardes die mogelijk zijn op
	// basis van de eerst gevonden waarde die matched.
	newPattern := []rune(pattern)

	for i, p := range pattern {
		if p != '?' {
			continue
		}

		// Zoek in de line de eerst matchende waarde, als geen waarde wordt
		// gevonden dan maakt het ook niet uit wat er ingevuld wordt.
		for n := i; n < len(line); n += len(pattern) {
			if line[n] != '?' {
				newPattern[i] = rune(line[n])
				break
			}
		}
	}

	return string(newPattern)
}

func isRepeating(line string, pattern string) bool {
	if pattern == "" {
		return false
	}

	for i, v := range line {
		if v == '?' {
			continue
		}
		if v != rune(pattern[i%len(pattern)]) {
			return false
		}
	}

	return true
}
