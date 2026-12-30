package main

import (
	"fmt"
	"os"

	"go-reloaded/reloaded"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . input.txt output.txt")
		return
	}
	inputFile, outputFile := os.Args[1], os.Args[2]

	data, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}
	if err := os.WriteFile(outputFile, []byte(reloaded.Format(string(data))), 0644); err != nil {
		fmt.Println("Error writing file:", err)
		return
	}
	fmt.Println("Processing complete! Output written to", outputFile)
}
