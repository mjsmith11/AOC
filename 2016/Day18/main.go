package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println("Part 1:", part1())
	fmt.Println("Part 2:", part2())
}

func part1() int {
	return countSafe(readInput(), 40)
}

func part2() int {
	return countSafe(readInput(), 400000)
}

// countSafe generates the given number of rows (including the first) and
// counts the safe tiles. A tile is a trap exactly when its left and right
// neighbours differ, which covers all four of the puzzle's rules.
func countSafe(first string, rows int) int {
	row := []byte(first)
	safe := 0
	for r := 0; r < rows; r++ {
		for _, c := range row {
			if c == '.' {
				safe++
			}
		}
		next := make([]byte, len(row))
		for i := range row {
			left, right := byte('.'), byte('.')
			if i > 0 {
				left = row[i-1]
			}
			if i < len(row)-1 {
				right = row[i+1]
			}
			if left != right {
				next[i] = '^'
			} else {
				next[i] = '.'
			}
		}
		row = next
	}
	return safe
}

func readInput() string {
	b, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	return strings.TrimSpace(string(b))
}
