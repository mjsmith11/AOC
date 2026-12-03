package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
)

func main() {
	fmt.Println("Part 1:", part1())
	fmt.Println("Part 2:", part2())
}

func part1() int {
	squares := 0
	inp := readInput()
	ySize := len(inp)
	xSize := len(inp[0])

	for y, row := range inp {
		for x, cell := range row {
			if cell {
				// cell is a tree. look for squares
				maxDx := xSize - x - 1
				maxDy := ySize - y - 1
				maxDelta := 0
				if maxDx < maxDy {
					maxDelta = maxDx
				} else {
					maxDelta = maxDy
				}
				for d := 1; d <= maxDelta; d++ {
					good := true
					good = good && inp[y][x+d]
					good = good && inp[y+d][x]
					good = good && inp[y+d][x+d]
					if good {
						squares++
					}
				}
			}
		}
	}
	return squares
}

func part2() int {
	squares := 0
	inp := readInput()
	ySize := len(inp)
	xSize := len(inp[0])

	for y, row := range inp {
		for x, cell := range row {
			if cell {
				_, yn, err := next(x, y, xSize, ySize)
				if err == nil {
					for y2 := yn; y2 < ySize; y2++ {
						for x2 := x + 1; x2 < xSize; x2++ {
							if inp[y2][x2] {
								dy := y2 - y
								dx := x2 - x
								good := true
								good = good && valid(x2-dy, y2+dx, xSize, ySize) && inp[y2+dx][x2-dy]
								good = good && valid(x-dy, y+dx, xSize, ySize) && inp[y+dx][x-dy]
								if good {
									squares++
								}
							}
						}
					}
				}
			}
		}
	}
	return squares
}

func valid(x, y, xmax, ymax int) bool {
	return x < xmax && y < ymax && x >= 0 && y >= 0
}

func next(x, y, xmax, ymax int) (int, int, error) {
	x++
	if x == xmax {
		y++
		x = 0
		if y == ymax {
			return 0, 0, errors.New("At the end")
		}
	}
	return x, y, nil
}

func readInput() [][]bool {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	a := make([][]bool, 0)

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		row := make([]bool, 0)
		str := scanner.Text()
		for _, r := range str {
			row = append(row, r == '#')
		}
		a = append(a, row)
	}
	return a
}
