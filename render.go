package main

import "strings"

func RenderLine(text string, font map[rune][]string) []string {
	result := []string{}
	for i := 0; i < 8; i++ {
		var line strings.Builder

		for _, chr := range text {
			lines := font[chr][i]
			line.WriteString(lines)
		}
		result = append(result, line.String())
	}
	return result
}
