package main

import "strings"

// Fix articles: change 'a' to 'an' when next word starts with vowel or h
func fixArticles(words []string) []string {
	vowels := "aeiouhAEIOUH"
	for i := 0; i < len(words)-1; i++ {
		if strings.ToLower(words[i]) == "a" {
			next := words[i+1]
			if len(next) > 0 && strings.ContainsAny(string(next[0]), vowels) {
				words[i] = "an"
			}
		}
	}
	return words
}