package main

import (
	"strconv"
	"strings"
)

// Capitalize the word immediately before (cap)
func applyCap(words []string) []string {
	for i := 0; i < len(words); i++ {
		if words[i] == "(cap)" && i > 0 {
			words[i-1] = strings.Title(words[i-1])
			words = append(words[:i], words[i+1:]...) // remove marker
			i-- // adjust index
		}
	}
	return words
}

// Uppercase the word immediately before (up)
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

// Lowercase the word immediately before (low)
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

// Multi-word uppercase (up, N)
func applyUpN(words []string) []string {
	for i := 0; i < len(words); i++ {
		if strings.HasPrefix(words[i], "(up,") && i > 0 {
			nStr := strings.TrimSuffix(strings.TrimPrefix(words[i], "(up,"), ")")
			n, err := strconv.Atoi(nStr)
			if err == nil {
				start := i - n
				if start < 0 {
					start = 0
				}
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

// Multi-word lowercase (low, N)
func applyLowN(words []string) []string {
	for i := 0; i < len(words); i++ {
		if strings.HasPrefix(words[i], "(low,") && i > 0 {
			nStr := strings.TrimSuffix(strings.TrimPrefix(words[i], "(low,"), ")")
			n, err := strconv.Atoi(nStr)
			if err == nil {
				start := i - n
				if start < 0 {
					start = 0
				}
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

// Multi-word capitalize (cap, N)
func applyCapN(words []string) []string {
	for i := 0; i < len(words); i++ {
		if strings.HasPrefix(words[i], "(cap,") && i > 0 {
			nStr := strings.TrimSuffix(strings.TrimPrefix(words[i], "(cap,"), ")")
			n, err := strconv.Atoi(nStr)
			if err == nil {
				start := i - n
				if start < 0 {
					start = 0
				}
				for j := start; j < i; j++ {
					words[j] = strings.Title(words[j])
				}
			}
			words = append(words[:i], words[i+1:]...)
			i--
		}
	}
	return words
}