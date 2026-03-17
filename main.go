package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . input.txt output.txt")
		return
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	data, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	text := string(data)
	words := strings.Fields(text)

	// 1. Join split tokens like ["(low,", "5)"] into one token "(low, 5)"
	words = mergeCommands(words)

	// 2. Apply N-based transformations first
	words = applyUpN(words)
	words = applyLowN(words)
	words = applyCapN(words)

	// 3. Apply single transformations
	words = applyUp(words)
	words = applyLow(words)
	words = applyCap(words)
	words = applyHex(words)
	words = applyBin(words)

	// 4. Polish text
	words = fixArticles(words)
	words = fixPunctuation(words)
	words = fixQuotes(words)

	result := strings.Join(words, " ")

	err = os.WriteFile(outputFile, []byte(result), 0644)
	if err != nil {
		fmt.Println("Error writing file:", err)
		return
	}

	fmt.Println("Processing complete! Output written to", outputFile)
}