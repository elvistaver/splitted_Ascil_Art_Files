package main

import (
	"bufio"
	"errors"
	"os"
)

func LoadBanner(filename string) (map[rune][]string, error) {
	banner:=[]string{}

	file, err := os.Open(filename)

	if err != nil {
		return nil, errors.New("file not found")
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan(){
		line:=scanner.Text()
		banner = append(banner, line)
	}
	if len(banner)==0{

		return nil, errors.New("empty file")
	}
	if len(banner) != 855{
		return nil, errors.New("curropt")
	}
	font:=make(map[rune][]string)

	for i:=1; i<len(banner); i+=9{
		block:=banner[i:i+8]
		char:=rune((i/9)+32)
		font[char]=block
	}
	return font, nil
}
