package main

import "errors"

func Validate(text string) (rune, error) {

	for _, chr := range text {

		if chr < 32 || chr > 126 {
			return chr, errors.New("invalid character")
		}
	}
	return 0, nil
}
