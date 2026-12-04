package main

import (
	"fmt"
	"os"
)

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		panic("Failed to open input file")
	}

	inputIndex := 0

	colours := []byte("roygbv")

	for i := 1; ; i++ {
		current := colours[i%len(colours)]
		if input[inputIndex] == current {
			inputIndex += 1
			if inputIndex >= len(input) {
				fmt.Println("Result", i)
				break
			}
		}
	}

}
