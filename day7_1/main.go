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

func parseInstruction(line string) (string, Instruction) {
	operation := getOperation(line)
	parts := strings.Split(line, " ")
	id := parts[0]

	switch operation {
	case OpExact:
		// A is at 10606,13707
		return id, Instruction{
			Operation: operation,
			Coords:    parseCoord(parts[3]),
		}
	case OpFrom:
		// B is +17,-161 from A
		return id, Instruction{
			Operation: operation,
			RefA:      parts[4],
			Coords:    parseCoord(parts[2]),
		}
	case OpBetween:
		// D is between E and B
		return id, Instruction{
			Operation: operation,
			RefA:      parts[3],
			RefB:      parts[5],
		}
	}

	panic("Bad operation")
}

func getInstruction(instructions map[string]Instruction, id string) Instruction {
	aInt, exists := instructions[id]
	if !exists {
		panic("Instruction doesn't exist")
	}

	return aInt
}

func resolveCoord(instructions map[string]Instruction, currentId string) Coord {
	current := getInstruction(instructions, currentId)

	switch current.Operation {
	case OpExact:
		fmt.Printf("%s is at %d,%d\n", currentId, current.Coords.X, current.Coords.Y)
		return current.Coords
	case OpFrom:
		fromPos := resolveCoord(instructions, current.RefA)

		coord := Coord{
			X: fromPos.X + current.Coords.X,
			Y: fromPos.Y + current.Coords.Y,
		}

		fmt.Printf("%s is at %d,%d\n", currentId, coord.X, coord.Y)
		return coord
	case OpBetween:
		aPos := resolveCoord(instructions, current.RefA)
		bPos := resolveCoord(instructions, current.RefB)

		distance := Coord{
			X: max(aPos.X, bPos.X) - min(aPos.X, bPos.X),
			Y: max(aPos.Y, bPos.Y) - min(aPos.Y, bPos.Y),
		}

		coord := Coord{
			X: min(aPos.X, bPos.X) + (distance.X / 2),
			Y: min(aPos.Y, bPos.Y) + (distance.Y / 2),
		}

		fmt.Printf("%s is at %d,%d\n", currentId, coord.X, coord.Y)
		return coord
	}

	panic("Bad operation")
}

func main() {
	// Read puzzle input
	file, err := os.Open("input.txt")
	if err != nil {
		panic("Failed to open input file")
	}

	instructions := map[string]Instruction{}
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		id, instruction := parseInstruction(line)
		instructions[id] = instruction
	}

	if scanner.Err() != nil {
		panic("Scanner error")
	}

	// Solve puzzle
	coords := resolveCoord(instructions, "SHOVEL")

	fmt.Printf("Shovel is at %d,%d\n", coords.X, coords.Y)
}
