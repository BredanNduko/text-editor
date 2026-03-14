package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	// Check command-line arguments
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . input.txt output.txt")
		return
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	// Read input file
	data, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	text := string(data)

	// Split text into words
	words := strings.Fields(text)

	// ------------------------------
	// Apply transformations
	// ------------------------------

	// Word casing
	words = applyUp(words)
	words = applyLow(words)
	words = applyCap(words)
	words = applyUpN(words)
	words = applyLowN(words)
	words = applyCapN(words)

	// Number conversions
	words = applyHex(words)
	words = applyBin(words)

	// Text polishing
	words = fixPunctuation(words)
	words = fixQuotes(words)
	// words = fixArticles(words)  ← will add later

	// Join words back into a single string
	result := strings.Join(words, " ")

	// Write output to file
	err = os.WriteFile(outputFile, []byte(result), 0644)
	if err != nil {
		fmt.Println("Error writing file:", err)
		return
	}

	fmt.Println("Processing complete! Output written to", outputFile)
}