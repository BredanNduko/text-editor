// Package reloaded corrects text that has editing commands written into it, such as
// "it was ten (up)".
package reloaded

import (
	"regexp"
	"strings"
)

// command matches everything the formatter understands, with or without spaces around it.
var command = regexp.MustCompile(`\((?:(?:hex|bin|up|low|cap)|(?:up|low|cap),\s*\d+)\)`)

// Format applies the commands and corrections. Line breaks are kept, and each line is
// corrected on its own.
func Format(text string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for i, line := range lines {
		lines[i] = formatLine(line)
	}
	return strings.Join(lines, "\n")
}

func formatLine(line string) string {
	line = command.ReplaceAllString(line, " $0 ") // "word(up)" means the same as "word (up)"
	words := mergeCommands(strings.Fields(line))
	words = applyCommands(words)
	words = fixPunctuation(words)
	words = fixQuotes(words)
	words = fixArticles(words)
	return strings.Join(words, " ")
}
