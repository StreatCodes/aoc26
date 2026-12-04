package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
)

func isCorner(grid [][]byte, x, y int) bool {
	if x > len(grid[0])-1 {
		return false
	}
	if y > len(grid)-1 {
		return false
	}
	return grid[y][x] == '#'
}

func main() {
	//Read puzzle input
	file, err := os.Open("input.txt")
	if err != nil {
		panic("Failed to open input file")
	}

	grid := [][]byte{}
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := slices.Clone(scanner.Bytes())
		grid = append(grid, line)
	}

	if scanner.Err() != nil {
		panic("Scanner error")
	}

	for _, line := range grid {
		fmt.Printf("%s\n", line)
	}

	//Solve puzzle
	count := 0
	for row := 0; row < len(grid); row++ {
		for col := 0; col < len(grid[0]); col++ {
			if grid[row][col] != '#' {
				continue
			}

			//Potential corner
			for i := col + 1; i < len(grid[0]); i++ {
				if grid[row][i] != '#' {
					continue
				}

				//Second corner, verify remaining 2
				dist := i - col
				if isCorner(grid, col, row+dist) && isCorner(grid, i, row+dist) {
					count += 1
				}
			}

		}
	}

	fmt.Println("Squares", count)
}
