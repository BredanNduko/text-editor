package main

import (
	"strings"
)

// Fix punctuation spacing
func fixPunctuation(words []string) []string {
	punct := map[string]bool{
		".": true, ",": true, "!": true, "?": true, ":": true, ";": true,
	}

	i := 0
	for i < len(words) {
		w := words[i]
		// Handle repeated punctuation like !! or ...
		if len(w) > 1 && (strings.Contains(w, "...") || strings.Contains(w, "!?") || strings.Contains(w, "!!") || strings.Contains(w, "??")) {
			i++
			continue
		}

		if punct[w] && i > 0 {
			// attach punctuation to previous word
			words[i-1] += w
			// remove current punctuation word
			words = append(words[:i], words[i+1:]...)
			continue
		}
		i++
	}
	return words
}