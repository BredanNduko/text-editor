package main

import "strings"

func fixPunctuation(words []string) []string {
	puncs := ".,!?:;"
	for i := 0; i < len(words); i++ {
		// If word starts with punctuation, move it to the previous word
		if len(words[i]) > 0 && strings.ContainsAny(string(words[i][0]), puncs) && i > 0 {
			// Find how many punctuation marks are at the start
			idx := 0
			for idx < len(words[i]) && strings.ContainsAny(string(words[i][idx]), puncs) {
				idx++
			}
			
			mark := words[i][:idx]
			words[i-1] += mark
			words[i] = words[i][idx:]
			
			// If word is now empty, remove it
			if words[i] == "" {
				words = append(words[:i], words[i+1:]...)
				i--
			}
		}
	}
	return words
}