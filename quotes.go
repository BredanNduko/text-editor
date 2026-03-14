package main

import "strings"

// Fix single quotes spacing
func fixQuotes(words []string) []string {
	for i := 0; i < len(words); i++ {
		if words[i] == "'" && i+2 < len(words) {
			// find the closing quote
			for j := i + 1; j < len(words); j++ {
				if words[j] == "'" {
					// join all words between quotes
					inside := strings.Join(words[i+1:j], " ")
					words[i] = "'" + inside + "'"
					// remove words i+1 to j
					words = append(words[:i+1], words[j+1:]...)
					break
				}
			}
		}
	}
	return words
}