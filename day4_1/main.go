package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"slices"
)

var colours = []byte("roygbv")

func expand(barcode []byte) [][]byte {

	res := slices.Index(barcode, '?')
	if res == -1 {
		return [][]byte{barcode}
	}

	expanded := [][]byte{}
	for _, c := range colours {
		new := slices.Clone(barcode)
		new[res] = c

		expanded = append(expanded, expand(new)...)
	}
	return expanded
}

func check(barcode, partial []byte) bool {
	for i := 0; i < len(barcode); i++ {
		if barcode[i] != partial[i%len(partial)] {
			return false
		}
	}

	return true
}

func solve(barcode []byte) []byte {
	for i := 1; i < len(barcode); i++ {
		partial := barcode[:i]
		if check(barcode, partial) {
			return partial
		}
	}

	return barcode
}

func main() {
	//Read puzzle input
	file, err := os.Open("input.txt")
	if err != nil {
		panic("Failed to open input file")
	}

	barcodes := [][]byte{}
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := slices.Clone(scanner.Bytes())
		barcodes = append(barcodes, line)
	}

	if scanner.Err() != nil {
		panic("Scanner error")
	}

	total := 0
	for _, barcode := range barcodes {
		expanded := expand(barcode)
		fmt.Println(len(expanded))

		smallest := math.MaxInt
		for _, b := range expanded {
			partial := solve(b)
			if len(partial) < smallest {
				smallest = len(partial)
			}
		}

		total += smallest
	}

	fmt.Println("Total:", total)
}
