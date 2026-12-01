package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

// Return the largest value in the map and remove it
func largest(m *map[int]int) int {
	lk := 0
	lv := 0
	for k, v := range *m {
		if v > lv {
			lv = v
			lk = k
		}
	}

	delete(*m, lk)
	return lk
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		panic("Failed to open input file")
	}
	scanner := bufio.NewScanner(file)

	results := map[int]int{}

	for scanner.Scan() {
		value, err := strconv.Atoi(scanner.Text())
		if err != nil {
			panic("Failed to convert string to int")
		}
		results[value] += 1
	}

	if scanner.Err() != nil {
		panic("Scanner error")
	}

	a := largest(&results)
	b := largest(&results)
	c := largest(&results)

	fmt.Println("Result:", a*b*c)

}
