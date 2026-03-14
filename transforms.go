package main

import (
	"strconv"
	"strings"
)

// ------------------------------
// Single-word transformations
// ------------------------------

// (up) → convert previous word to uppercase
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

// (low) → convert previous word to lowercase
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

// (cap) → capitalize previous word
func applyCap(words []string) []string {
	for i := 0; i < len(words); i++ {
		if words[i] == "(cap)" && i > 0 {
			w := words[i-1]
			if len(w) > 0 {
				words[i-1] = strings.ToUpper(w[:1]) + strings.ToLower(w[1:])
			}
			words = append(words[:i], words[i+1:]...)
			i--
		}
	}
	return words
}

// ------------------------------
// Multi-word transformations
// ------------------------------

// (up, N) → uppercase previous N words
func applyUpN(words []string) []string {
	for i := 0; i < len(words); i++ {
		if strings.HasPrefix(words[i], "(up,") && strings.HasSuffix(words[i], ")") && i > 0 {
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

// (low, N) → lowercase previous N words
func applyLowN(words []string) []string {
	for i := 0; i < len(words); i++ {
		if strings.HasPrefix(words[i], "(low,") && strings.HasSuffix(words[i], ")") && i > 0 {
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

// (cap, N) → capitalize previous N words
func applyCapN(words []string) []string {
	for i := 0; i < len(words); i++ {
		if strings.HasPrefix(words[i], "(cap,") && strings.HasSuffix(words[i], ")") && i > 0 {
			nStr := strings.TrimSuffix(strings.TrimPrefix(words[i], "(cap,"), ")")
			n, err := strconv.Atoi(nStr)
			if err == nil {
				start := i - n
				if start < 0 {
					start = 0
				}
				for j := start; j < i; j++ {
					w := words[j]
					if len(w) > 0 {
						words[j] = strings.ToUpper(w[:1]) + strings.ToLower(w[1:])
					}
				}
			}
			words = append(words[:i], words[i+1:]...)
			i--
		}
	}
	return words
}