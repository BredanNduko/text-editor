package reloaded

import "strings"

// fixArticles changes "a" to "an" when the next word starts with a vowel or an h, and
// keeps the capital in "A apple".
func fixArticles(words []string) []string {
	for i := 0; i < len(words)-1; i++ {
		article := strings.TrimLeft(words[i], "'(\"")
		next := strings.TrimLeft(words[i+1], "'(\"")
		if strings.EqualFold(article, "a") && next != "" && strings.ContainsRune("aeiouhAEIOUH", rune(next[0])) {
			words[i] += "n"
		}
	}
	return words
}
