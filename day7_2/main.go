package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	OpExact = iota
	OpFrom
	OpBetween
)

type Coord struct {
	X int
	Y int
}

type Instruction struct {
	ID        string
	Operation int
	RefA      string
	RefB      string
	Coords    Coord
}

func getOperation(line string) int {
	if strings.Contains(line, "at") {
		return OpExact
	}
	if strings.Contains(line, "from") {
		return OpFrom
	}
	if strings.Contains(line, "between") {
		return OpBetween
	}

	panic("Bad operation")
}

func parseCoord(coordStr string) Coord {
	parts := strings.Split(coordStr, ",")
	x, err := strconv.Atoi(parts[0])
	if err != nil {
		panic("Error parsing string")
	}

	y, err := strconv.Atoi(parts[1])
	if err != nil {
		panic("Error parsing string")
	}

	return Coord{
		X: x,
		Y: y,
	}
}

func parseInstruction(line string) Instruction {
	operation := getOperation(line)
	parts := strings.Split(line, " ")
	id := parts[0]

	switch operation {
	case OpExact:
		// A is at 10606,13707
		return Instruction{
			ID:        id,
			Operation: operation,
			Coords:    parseCoord(parts[3]),
		}
	case OpFrom:
		// B is +17,-161 from A
		return Instruction{
			ID:        id,
			Operation: operation,
			RefA:      parts[4],
			Coords:    parseCoord(parts[2]),
		}
	case OpBetween:
		// D is between E and B
		return Instruction{
			ID:        id,
			Operation: operation,
			RefA:      parts[3],
			RefB:      parts[5],
		}
	}

	panic("Bad operation")
}

func trySolveProngs(coords map[string]Coord, current Instruction) {
	left, lok := coords[current.RefA]
	center, cok := coords[current.ID]
	right, rok := coords[current.RefB]

	if lok && cok {
		x := left.X - center.X
		y := left.Y - center.Y

		coord := Coord{
			X: center.X - x,
			Y: center.Y - y,
		}
		fmt.Println("Solved prong", current.RefB)
		coords[current.RefB] = coord
	}

	if cok && rok {
		x := right.X - center.X
		y := right.Y - center.Y

		coord := Coord{
			X: center.X - x,
			Y: center.Y - y,
		}
		fmt.Println("Solved prong", current.RefA)
		coords[current.RefA] = coord
	}
}

func tryResolveOffset(coords map[string]Coord, current Instruction) {
	fromPos, ok := coords[current.ID]
	if !ok {
		return
	}

	coord := Coord{
		X: fromPos.X - current.Coords.X,
		Y: fromPos.Y - current.Coords.Y,
	}

	coords[current.RefA] = coord
}

func resolveCoord(coords map[string]Coord, current Instruction) (Coord, bool) {
	switch current.Operation {
	case OpExact:
		return current.Coords, true
	case OpFrom:
		fromPos, ok := coords[current.RefA]
		if !ok {
			tryResolveOffset(coords, current)
			return Coord{}, false
		}

		coord := Coord{
			X: fromPos.X + current.Coords.X,
			Y: fromPos.Y + current.Coords.Y,
		}

		return coord, true
	case OpBetween:
		aPos, ok := coords[current.RefA]
		if !ok {
			trySolveProngs(coords, current)
			return Coord{}, false
		}

		bPos, ok := coords[current.RefB]
		if !ok {
			trySolveProngs(coords, current)
			return Coord{}, false
		}

		distance := Coord{
			X: max(aPos.X, bPos.X) - min(aPos.X, bPos.X),
			Y: max(aPos.Y, bPos.Y) - min(aPos.Y, bPos.Y),
		}

		coord := Coord{
			X: min(aPos.X, bPos.X) + (distance.X / 2),
			Y: min(aPos.Y, bPos.Y) + (distance.Y / 2),
		}

		return coord, true
	}

	panic("Bad operation")
}

func main() {
	// Read puzzle input
	file, err := os.Open("input.txt")
	if err != nil {
		panic("Failed to open input file")
	}

	instructions := []Instruction{}
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		instruction := parseInstruction(line)
		instructions = append(instructions, instruction)
	}

	if scanner.Err() != nil {
		panic("Scanner error")
	}

	// Solve puzzle
	fmt.Printf("%d instructions\n", len(instructions))

	coords := map[string]Coord{}
	for {
		count := len(coords)
		for _, instruction := range instructions {
			res, ok := resolveCoord(coords, instruction)
			if ok {
				coords[instruction.ID] = res
			}
		}

		fmt.Printf("%d coords\n", len(coords))
		if count == len(coords) {
			break
		}
	}

	x, solved := coords["X"]
	if solved {
		fmt.Println("Solved", x)
	} else {
		fmt.Println("Not solved :(")
	}

	// fmt.Printf("Barrel of quantum uncertainty is at %d,%d\n", coords.X, coords.Y)

}
