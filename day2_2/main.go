package main

import (
	"fmt"
	"os"
	"slices"
)

var colours = []byte("roygbv")

func distance(source, dest byte) int {
	start := slices.Index(colours, source)
	end := slices.Index(colours, dest)

	for i := 1; ; i++ {
		current := start + i
		if current >= len(colours) {
			current -= 6
		}

		if current == end {
			return i
		}
	}
}

func count(input []byte, char byte) int {
	total := 0
	for _, v := range input {
		if v == char {
			total += 1
		}
	}
	return total
}

func findLongest(input []byte, start byte) int {
	largest := 0
	largestIndex := 0
	for i, c := range input {
		dist := distance(start, c)
		if dist > largest {
			largest = dist
			largestIndex = i
		}
	}

	total := largest
	nextInput := slices.Clone(input)
	nextInput = slices.Delete(nextInput, largestIndex, largestIndex+1)
	if len(nextInput) > 0 {
		total += findLongest(nextInput, input[largestIndex])
	}

	return total
}

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		panic("Failed to open input file")
	}

	total := 0
	filteredInput := []byte{}
	for _, c := range colours {
		amount := count(input, c)
		if amount == 0 {
			continue
		}

		if amount > 1 {
			total += (amount - 1) * 6
		}

		filteredInput = append(filteredInput, c)
	}

	fmt.Println("base amount", total)
	fmt.Println("new input", string(filteredInput))

	total += findLongest(filteredInput, 'r')
	fmt.Println("Total", total)
}
