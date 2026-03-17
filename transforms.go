package main

import (
	"strconv"
	"strings"
)

func capitalize(word string) string {
	if len(word) == 0 {
		return word
	}
	return strings.ToUpper(string(word[0])) + strings.ToLower(word[1:])
}

func mergeCommands(words []string) []string {
	var merged []string
	for i := 0; i < len(words); i++ {
		// Detects if the current word is the start of an N-command
		if (words[i] == "(up," || words[i] == "(low," || words[i] == "(cap,") && i+1 < len(words) {
			cmd := words[i] + " " + words[i+1]
			merged = append(merged, cmd)
			i++
		} else {
			merged = append(merged, words[i])
		}
	}
	return merged
}

func applyCap(words []string) []string {
	for i := 0; i < len(words); i++ {
		if words[i] == "(cap)" && i > 0 {
			words[i-1] = capitalize(words[i-1])
			words = append(words[:i], words[i+1:]...)
			i--
		}
	}
	return words
}

func applyUp(words []string) []string {
	for i := 0; i < len(words); i++ {
		if words[i] == "(up)" && i > 0 {
			words[i-1] = strings.ToUpper(words[i-1])
			words = append(words[:i], words[i+1:]...)
			i--
		}
	}
	return words
}

func applyLow(words []string) []string {
	for i := 0; i < len(words); i++ {
		if words[i] == "(low)" && i > 0 {
			words[i-1] = strings.ToLower(words[i-1])
			words = append(words[:i], words[i+1:]...)
			i--
		}
	}
	return words
}

func applyUpN(words []string) []string {
	for i := 0; i < len(words); i++ {
		if strings.HasPrefix(words[i], "(up,") && i > 0 {
			nStr := strings.TrimSuffix(strings.TrimPrefix(words[i], "(up,"), ")")
			n, err := strconv.Atoi(strings.TrimSpace(nStr))
			if err == nil {
				start := i - n
				if start < 0 { start = 0 }
				for j := start; j < i; j++ {
					words[j] = strings.ToUpper(words[j])
				}
			}
			words = append(words[:i], words[i+1:]...)
			i--
		}
	}
	return words
}

func applyLowN(words []string) []string {
	for i := 0; i < len(words); i++ {
		if strings.HasPrefix(words[i], "(low,") && i > 0 {
			nStr := strings.TrimSuffix(strings.TrimPrefix(words[i], "(low,"), ")")
			n, err := strconv.Atoi(strings.TrimSpace(nStr))
			if err == nil {
				start := i - n
				if start < 0 { start = 0 }
				for j := start; j < i; j++ {
					words[j] = strings.ToLower(words[j])
				}
			}
			words = append(words[:i], words[i+1:]...)
			i--
		}
	}
	return words
}

func applyCapN(words []string) []string {
	for i := 0; i < len(words); i++ {
		if strings.HasPrefix(words[i], "(cap,") && i > 0 {
			nStr := strings.TrimSuffix(strings.TrimPrefix(words[i], "(cap,"), ")")
			n, err := strconv.Atoi(strings.TrimSpace(nStr))
			if err == nil {
				start := i - n
				if start < 0 { start = 0 }
				for j := start; j < i; j++ {
					words[j] = capitalize(words[j])
				}
			}
			words = append(words[:i], words[i+1:]...)
			i--
		}
	}
	return words
}