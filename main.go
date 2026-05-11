package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args)!=3{
		fmt.Println("invalid parse of argument")
		return
	}
	input := os.Args[1]
	input2:= os.Args[2]

	banner, err := LoadBanner(input2+".txt")
	if err != nil {
		fmt.Println("file not found")
	}
	final := GenerateArt(input, banner)
	fmt.Print(final)
}
