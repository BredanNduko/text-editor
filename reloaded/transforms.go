package reloaded

import (
	"strconv"
	"strings"
	"unicode"
)

func capitalize(word string) string {
	letters := []rune(strings.ToLower(word))
	for i, letter := range letters {
		if unicode.IsLetter(letter) {
			letters[i] = unicode.ToUpper(letter)
			break
		}
	}
	return string(letters)
}

// mergeCommands joins split tokens like "(low," and "5)" into "(low, 5)".
func mergeCommands(words []string) []string {
	var merged []string
	for i := 0; i < len(words); i++ {
		if (words[i] == "(up," || words[i] == "(low," || words[i] == "(cap,") && i+1 < len(words) {
			merged = append(merged, words[i]+" "+words[i+1])
			i++
		} else {
			merged = append(merged, words[i])
		}
	}
	return merged
}

// applyCommands reads from left to right. A command changes the words just before it and
// then disappears.
func applyCommands(words []string) []string {
	var done []string
	for _, word := range words {
		if !command.MatchString(word) {
			done = append(done, word)
			continue
		}
		name, count, counted := strings.Cut(strings.Trim(word, "()"), ",")
		reach := 1
		if counted {
			reach, _ = strconv.Atoi(strings.TrimSpace(count))
		}
		change := changes[name]
		for i := len(done) - 1; i >= 0 && reach > 0; i-- {
			if isPunctuation(done[i]) {
				continue // a comma on its own isn't a word
			}
			done[i] = change(done[i])
			reach--
		}
	}
	return done
}

var changes = map[string]func(string) string{
	"up":  strings.ToUpper,
	"low": strings.ToLower,
	"cap": capitalize,
	"hex": func(word string) string { return toDecimal(word, 16) },
	"bin": func(word string) string { return toDecimal(word, 2) },
}
