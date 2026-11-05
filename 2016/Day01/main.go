package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Part 1:", part1())
	fmt.Println("Part 2:", part2())
}

type instruction struct {
	turn  byte
	steps int
}

func part1() int {
	x, y := 0, 0
	// directions in clockwise order: North, East, South, West
	dx := []int{0, 1, 0, -1}
	dy := []int{1, 0, -1, 0}
	dir := 0
	for _, ins := range readInput() {
		if ins.turn == 'R' {
			dir = (dir + 1) % 4
		} else {
			dir = (dir + 3) % 4
		}
		x += dx[dir] * ins.steps
		y += dy[dir] * ins.steps
	}
	return abs(x) + abs(y)
}

func part2() int {
	x, y := 0, 0
	dx := []int{0, 1, 0, -1}
	dy := []int{1, 0, -1, 0}
	dir := 0
	type point struct{ x, y int }
	visited := map[point]bool{{0, 0}: true}
	for _, ins := range readInput() {
		if ins.turn == 'R' {
			dir = (dir + 1) % 4
		} else {
			dir = (dir + 3) % 4
		}
		// walk one block at a time since intermediate locations count
		for i := 0; i < ins.steps; i++ {
			x += dx[dir]
			y += dy[dir]
			p := point{x, y}
			if visited[p] {
				return abs(x) + abs(y)
			}
			visited[p] = true
		}
	}
	panic("no location visited twice")
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func readInput() []instruction {
	return parseInput(readFile("input.txt"))
}

func readFile(name string) string {
	b, err := os.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func parseInput(s string) []instruction {
	var res []instruction
	for _, p := range strings.Split(strings.TrimSpace(s), ", ") {
		n, err := strconv.Atoi(p[1:])
		if err != nil {
			panic(err)
		}
		res = append(res, instruction{turn: p[0], steps: n})
	}
	return res
}
