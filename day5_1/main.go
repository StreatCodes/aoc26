package main

import (
	"bytes"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	OpAppend = iota
	OpMultiply
	OpDivide
	OpTranslate
	OpOctal
	OpBackspace
)

type Button = struct {
	Operation int
	A         int
	B         int
}

func bytesToInt(input []byte) int {
	a, err := strconv.Atoi(string(input))
	if err != nil {
		panic(err)
	}

	return a
}

func isConstant(input []byte) bool {
	for _, v := range input {
		res := bytes.IndexByte([]byte("0123456789"), v)
		if res == -1 {
			return false
		}
	}

	return true
}

func parseButton(input []byte) Button {
	switch true {
	case isConstant(input):
		return Button{
			Operation: OpAppend,
			A:         bytesToInt(input),
		}
	case bytes.HasPrefix(input, []byte{'*'}):
		return Button{
			Operation: OpMultiply,
			A:         bytesToInt(input[1:]),
		}
	case bytes.HasPrefix(input, []byte{'/'}):
		return Button{
			Operation: OpDivide,
			A:         bytesToInt(input[1:]),
		}
	case bytes.Contains(input, []byte("->")):
		vals := bytes.Split(input, []byte("->"))
		return Button{
			Operation: OpTranslate,
			A:         bytesToInt(vals[0]),
			B:         bytesToInt(vals[1]),
		}
	case bytes.Equal(input, []byte("oct")):
		return Button{
			Operation: OpOctal,
		}
	case bytes.Equal(input, []byte("bksp")):
		return Button{
			Operation: OpBackspace,
		}
	default:
		fmt.Println("UNHANDLED", string(input))
	}

	return Button{}
}

func calculate(buttons []Button, results map[int]bool, depth, value int) {
	if depth == 0 {
		results[value] = true
		return
	}

	for _, button := range buttons {
		var err error
		var newValue int
		switch button.Operation {
		case OpAppend:
			strVal := fmt.Sprintf("%d%d", value, button.A)
			newValue, err = strconv.Atoi(strVal)
		case OpMultiply:
			if value == 0 {
				continue //Skip 0's
			}
			newValue = value * button.A
		case OpDivide:
			if value == 0 {
				continue //Skip 0's
			}
			newValue = value / button.A
		case OpTranslate:
			strVal := fmt.Sprintf("%d", value)
			strVal = strings.Replace(strVal, fmt.Sprintf("%d", button.A), fmt.Sprintf("%d", button.B), -1)
			newValue, err = strconv.Atoi(strVal)
		case OpOctal:
			if value == 0 {
				continue //Skip 0's
			}
			strVal := fmt.Sprintf("%o", value)
			newValue, err = strconv.Atoi(strVal)
		case OpBackspace:
			if value == 0 {
				continue //Skip 0's
			}
			strVal := fmt.Sprintf("%d", value)
			if len(strVal) == 1 {
				continue
			}
			newValue, err = strconv.Atoi(strVal[:len(strVal)-1])
		}

		if err != nil {
			panic(err)
		}

		results[newValue] = true
		calculate(buttons, results, depth-1, newValue)
	}
}

func main() {
	//Read puzzle input
	input, err := os.ReadFile("input.txt")
	if err != nil {
		panic("Failed to open input file")
	}

	buttons := []Button{}
	values := bytes.Split(input, []byte(" "))
	for _, v := range values {
		buttons = append(buttons, parseButton(v[1:len(v)-1]))
	}

	// Solve puzzle
	results := map[int]bool{}
	results[0] = true

	for i := 0; i < 4; i++ {
		calculate(buttons, results, i, 0)
	}

	total := 0
	for k := range results {
		total += k
	}

	fmt.Println("Total:", total)
}
