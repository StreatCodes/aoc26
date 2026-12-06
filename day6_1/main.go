package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"slices"
	"strconv"
)

func parseId(id []byte) int {
	res, err := strconv.Atoi(string(id))
	if err != nil {
		fmt.Println("Failed to parse id", string(id), err)
		panic("Error parsing ID")
	}

	return res
}

func connectLight(lights map[int][]int, source, dest int) {
	current, exists := lights[source]
	if !exists {
		lights[source] = []int{dest}
	} else {
		lights[source] = append(current, dest)
	}
}

func solveTopRow(lights map[int][]int, corner int) []int {
	row := []int{corner}
	for {
		left := row[len(row)-1]
		neighbours, _ := lights[left]
		if len(neighbours) == 2 && len(row) > 1 {
			break // End of row
		}

		for _, v := range neighbours {
			potential, _ := lights[v]
			if len(potential) <= 3 && slices.Index(row, v) == -1 {
				row = append(row, v)
				break
			}

		}
	}

	return row
}

func solveNextRow(lights map[int][]int, grid [][]int) []int {
	prevRow := grid[len(grid)-1]
	newRow := []int{}
	for _, above := range prevRow {
		neighbours, _ := lights[above]
		for _, neighbour := range neighbours {
			//Check the ID isn't in the previous row
			if slices.Index(prevRow, neighbour) != -1 {
				continue
			}
			//If not top row check the ID isn't in the one above either
			if len(grid) > 1 {
				twoPrior := grid[len(grid)-2]
				if slices.Index(twoPrior, neighbour) != -1 {
					continue
				}
			}
			//The remaining ID is what we want
			newRow = append(newRow, neighbour)
		}
	}

	return newRow
}

func main() {
	// Read puzzle input
	file, err := os.Open("input.txt")
	if err != nil {
		panic("Failed to open input file")
	}

	lines := [][]byte{}
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := slices.Clone(scanner.Bytes())
		lines = append(lines, line)
	}

	if scanner.Err() != nil {
		panic("Scanner error")
	}

	lights := map[int][]int{}
	for _, line := range lines {
		parts := bytes.Split(line, []byte{'-'})
		source := parseId(parts[0])
		dests := bytes.Split(parts[1], []byte{','})

		for _, destStr := range dests {
			dest := parseId(destStr)
			connectLight(lights, source, dest)
			connectLight(lights, dest, source)
		}

	}

	// Resolve grid
	corner := 0
	for k, v := range lights {
		if len(v) == 2 {
			fmt.Printf("Corner %d\n", k)
			corner = k
			break
		}
	}

	top := solveTopRow(lights, corner)
	grid := [][]int{top}
	for {
		next := solveNextRow(lights, grid)
		grid = append(grid, next)

		//The final light will only have two neighbours
		lastCell := next[len(next)-1]
		lNeighbours, _ := lights[lastCell]
		if len(lNeighbours) == 2 {
			break
		}
	}

	for _, row := range grid {
		fmt.Printf("%v\n", row)
	}

	x := len(grid[0]) / 2
	y := len(grid) / 2

	fmt.Println("Center ID:", grid[y][x])
}
