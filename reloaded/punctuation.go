package reloaded

import "strings"

const marks = ".,!?:;"

func isPunctuation(word string) bool {
	return word != "" && strings.Trim(word, marks+"'") == ""
}

// fixPunctuation moves marks at the start of a word to the end of the word before it.
func fixPunctuation(words []string) []string {
	var fixed []string
	for _, word := range words {
		rest := strings.TrimLeft(word, marks)
		if start := word[:len(word)-len(rest)]; start != "" && len(fixed) > 0 {
			fixed[len(fixed)-1] += start
			word = rest
		}
		if word != "" {
			fixed = append(fixed, word)
		}
	}
	return fixed
}
