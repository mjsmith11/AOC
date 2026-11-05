package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	fmt.Println("Part 1:", part1())
	fmt.Println("Part 2:", part2())
}

func part1() string {
	keypad := []string{
		"123",
		"456",
		"789",
	}
	return solve(readInput(), keypad, 1, 1)
}

func part2() string {
	keypad := []string{
		"  1  ",
		" 234 ",
		"56789",
		" ABC ",
		"  D  ",
	}
	return solve(readInput(), keypad, 2, 0)
}

// solve walks the keypad starting at (row, col) and returns the button
// at the end of each line of instructions.
func solve(lines []string, keypad []string, row, col int) string {
	code := ""
	for _, line := range lines {
		for _, c := range line {
			r, cl := row, col
			switch c {
			case 'U':
				r--
			case 'D':
				r++
			case 'L':
				cl--
			case 'R':
				cl++
			}
			if r >= 0 && r < len(keypad) && cl >= 0 && cl < len(keypad[r]) && keypad[r][cl] != ' ' {
				row, col = r, cl
			}
		}
		code += string(keypad[row][col])
	}
	return code
}

func readInput() []string {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	var lines []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if scanner.Text() != "" {
			lines = append(lines, scanner.Text())
		}
	}
	return lines
}
