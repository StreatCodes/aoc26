package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
)

func solveable(barcode, partial []byte) bool {
	for i := 0; i < len(barcode); i++ {
		c := partial[i%len(partial)]
		if barcode[i] != '?' && c != '?' && barcode[i] != c {
			return false
		}
	}

	return true
}

func containsColour(partial []byte) bool {
	for _, v := range partial {
		if v != '?' {
			return true
		}
	}

	return false
}

func main() {
	//Read puzzle input
	file, err := os.Open("input.txt")
	if err != nil {
		panic("Failed to open input file")
	}

	barcode := []byte{}
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := slices.Clone(scanner.Bytes())
		barcode = slices.Concat(barcode, line)
	}

	if scanner.Err() != nil {
		panic("Scanner error")
	}

	// Solve puzzle
	for i := 1; i < len(barcode); i++ {
		if !containsColour(barcode[:i]) {
			continue
		}

		if solveable(barcode, barcode[:i]) {
			fmt.Println("Shortest", i)
			return
		}
	}

	panic("Unreachable.")
}
