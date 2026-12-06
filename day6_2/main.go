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

func flipX(grid [][]int) {
	for i := 0; i < len(grid); i++ {
		slices.Reverse(grid[i])
	}
}

func flipY(grid [][]int) {
	slices.Reverse(grid)
}

func rotate(grid [][]int) [][]int {
	newGrid := make([][]int, len(grid))
	for i := 0; i < len(grid); i++ {
		newGrid[i] = make([]int, len(grid[0]))
	}

	for i := 0; i < len(grid); i++ {
		for j := 0; j < len(grid[0]); j++ {
			newGrid[i][len(grid[0])-1-j] = grid[j][i]
		}
	}

	return newGrid
}

type Coord = struct {
	X int
	Y int
}

func validCoord(grid [][]int, coord Coord) bool {
	if coord.X > 0 && coord.X < len(grid[0]) && coord.Y > 0 && coord.Y < len(grid) {
		return true
	}
	return false
}

func findValue(grid [][]int, value int) Coord {
	for row := 0; row < len(grid); row++ {
		for col := 0; col < len(grid[0]); col++ {
			if grid[row][col] == value {
				return Coord{X: col, Y: row}
			}
		}
	}
	panic("Not found")
}

// The light with ID 1 goes at coordinates 47,30.
// The light with ID 2 goes at coordinates 29,59.
// The light with ID 3 goes at coordinates 56,35.
func checkSolved(grid [][]int) bool {
	base := Coord{X: 47, Y: 30}
	second := Coord{X: -18, Y: 29}
	third := Coord{X: 27, Y: -24}

	current := findValue(grid, 1)

	current.X += second.X
	current.Y += second.Y
	if !validCoord(grid, current) || grid[current.Y][current.X] != 2 {
		return false
	}

	current.X += third.X
	current.Y += third.Y
	if !validCoord(grid, current) || grid[current.Y][current.X] != 3 {
		return false
	}

	original := findValue(grid, 1)
	base.X -= original.X
	base.Y -= original.Y

	year := findValue(grid, 2026)

	// fmt.Printf("%d, %d\n", year.X, year.Y)
	fmt.Printf("2026 is at %d,%d\n", year.X+base.X, year.Y+base.Y)

	return true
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
	fmt.Printf("Width: %d height: %d\n", len(grid[0]), len(grid))

	for i := 0; i < 4; i++ {
		if checkSolved(grid) {
			break
		}
		flipX(grid)
		if checkSolved(grid) {
			break
		}
		flipY(grid)
		if checkSolved(grid) {
			break
		}
		flipX(grid)
		if checkSolved(grid) {
			break
		}
		flipY(grid)
		grid = rotate(grid)
	}

}
