package main

import (
	"fmt"
	"os"
)

func printUsage() {
	fmt.Println("Usage: go run . [STRING] [BANNER]")
}

func main() {
	args := os.Args[1:]

	// Validate arguments
	if len(args) < 1 || len(args) > 2 {
		printUsage()
		return
	}

	input := args[0]
	banner := "standard"

	// Optional banner
	if len(args) == 2 {
		banner = args[1]
	}

	// Call renderer 
	output, err := RenderASCII(input, banner)
	if err != nil {
		fmt.Println(err)
		return
	}

	// Print result
	fmt.Print(output)
}