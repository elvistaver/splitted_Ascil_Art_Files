package main

import "strings"

func SplitArg(text string) []string {

	input := strings.Split(text, "\\n")
	return input
}
