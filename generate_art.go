package main

import "strings"

func GenerateArt(text string, banner map[rune][]string) string {
	var result strings.Builder

	if text == "" {
		return ""
	}

	input := strings.ReplaceAll(text, "\n", "\\n")
	newline := SplitArg(input)

	for i, word := range newline {
		if word == "" {
			if i == len(newline)-1 {
				continue
			}
			result.WriteString("\n")
			continue
		}
		lines := RenderLine(word, banner)

		for _, line := range lines {

			result.WriteString(line + "\n")
		}
	}
	return result.String()
}
