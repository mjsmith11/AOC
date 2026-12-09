package main

import (
	"fmt"

	"github.com/mjsmith11/AOC/lib/input"
)

func main() {
	instructions := input.Read("input.txt")
	fmt.Println("Part 1:", finalFloor(instructions))
	fmt.Println("Part 2:", firstBasementPosition(instructions))
}

// finalFloor follows the instructions from floor 0: '(' goes up, ')' goes down.
func finalFloor(instructions string) int {
	floor := 0
	for _, c := range instructions {
		switch c {
		case '(':
			floor++
		case ')':
			floor--
		}
	}
	return floor
}

// firstBasementPosition returns the 1-based position of the first instruction
// that takes Santa to floor -1, or 0 if he never gets there.
func firstBasementPosition(instructions string) int {
	floor := 0
	for i, c := range instructions {
		switch c {
		case '(':
			floor++
		case ')':
			floor--
		}
		if floor == -1 {
			return i + 1
		}
	}
	return 0
}
