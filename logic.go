package main

import (
	"fmt"
	"os"
	"strings"
)

// RenderASCII now RETURNS the ASCII string
func RenderASCII(input string, banner string) (string, error) {

	filePath := "banners/" + banner + ".txt"

	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("error reading banner file")
	}

	lines := strings.Split(string(data), "\n")

	var result strings.Builder

	for row := 0; row < 8; row++ {
		for _, char := range input {

			if char < 32 || char > 126 {
				continue
			}

			index := (int(char) - 32) * 9
			result.WriteString(lines[index+row])
		}
		result.WriteString("\n")
	}

	return result.String(), nil
}
