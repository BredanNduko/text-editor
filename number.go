package main

import (
	"strconv"
)

// (hex) → convert previous word from hex to decimal
func applyHex(words []string) []string {
	for i := 0; i < len(words); i++ {
		if words[i] == "(hex)" && i > 0 {
			val, err := strconv.ParseInt(words[i-1], 16, 64)
			if err == nil {
				words[i-1] = strconv.FormatInt(val, 10)
			}
			words = append(words[:i], words[i+1:]...)
			i--
		}
	}
	return words
}

// (bin) → convert previous word from binary to decimal
func applyBin(words []string) []string {
	for i := 0; i < len(words); i++ {
		if words[i] == "(bin)" && i > 0 {
			val, err := strconv.ParseInt(words[i-1], 2, 64)
			if err == nil {
				words[i-1] = strconv.FormatInt(val, 10)
			}
			words = append(words[:i], words[i+1:]...)
			i--
		}
	}
	return words
}