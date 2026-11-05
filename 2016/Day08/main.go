package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println("Part 1:", part1())
	fmt.Println("Part 2:")
	part2()
}

func part1() int {
	screen := run(readInput(), 50, 6)
	count := 0
	for _, row := range screen {
		for _, on := range row {
			if on {
				count++
			}
		}
	}
	return count
}

// part2 prints the screen so the letters can be read.
func part2() {
	for _, row := range run(readInput(), 50, 6) {
		line := ""
		for _, on := range row {
			if on {
				line += "#"
			} else {
				line += " "
			}
		}
		fmt.Println(line)
	}
}

// run applies the instructions to a blank screen of the given size.
func run(instructions []string, width, height int) [][]bool {
	screen := make([][]bool, height)
	for y := range screen {
		screen[y] = make([]bool, width)
	}

	for _, ins := range instructions {
		var a, b int
		switch {
		case strings.HasPrefix(ins, "rect"):
			fmt.Sscanf(ins, "rect %dx%d", &a, &b)
			for y := 0; y < b; y++ {
				for x := 0; x < a; x++ {
					screen[y][x] = true
				}
			}
		case strings.HasPrefix(ins, "rotate row"):
			fmt.Sscanf(ins, "rotate row y=%d by %d", &a, &b)
			row := make([]bool, width)
			for x := 0; x < width; x++ {
				row[(x+b)%width] = screen[a][x]
			}
			screen[a] = row
		case strings.HasPrefix(ins, "rotate column"):
			fmt.Sscanf(ins, "rotate column x=%d by %d", &a, &b)
			col := make([]bool, height)
			for y := 0; y < height; y++ {
				col[(y+b)%height] = screen[y][a]
			}
			for y := 0; y < height; y++ {
				screen[y][a] = col[y]
			}
		}
	}
	return screen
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
