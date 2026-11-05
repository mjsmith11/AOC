package main

import (
	"fmt"
	"math/bits"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Part 1:", part1())
	fmt.Println("Part 2:", part2())
}

type point struct{ x, y int }

func part1() int {
	return shortestPath(readInput(), point{1, 1}, point{31, 39})
}

// part2 counts the locations reachable in at most 50 steps.
func part2() int {
	favorite := readInput()
	start := point{1, 1}
	seen := map[point]bool{start: true}
	frontier := []point{start}
	for steps := 0; steps < 50; steps++ {
		var next []point
		for _, p := range frontier {
			for _, d := range []point{{0, 1}, {1, 0}, {0, -1}, {-1, 0}} {
				n := point{p.x + d.x, p.y + d.y}
				if !seen[n] && isOpen(favorite, n) {
					seen[n] = true
					next = append(next, n)
				}
			}
		}
		frontier = next
	}
	return len(seen)
}

func isOpen(favorite int, p point) bool {
	if p.x < 0 || p.y < 0 {
		return false
	}
	n := p.x*p.x + 3*p.x + 2*p.x*p.y + p.y + p.y*p.y + favorite
	return bits.OnesCount(uint(n))%2 == 0
}

// shortestPath does a breadth-first search through the open spaces.
func shortestPath(favorite int, from, to point) int {
	seen := map[point]bool{from: true}
	frontier := []point{from}
	for steps := 0; len(frontier) > 0; steps++ {
		var next []point
		for _, p := range frontier {
			if p == to {
				return steps
			}
			for _, d := range []point{{0, 1}, {1, 0}, {0, -1}, {-1, 0}} {
				n := point{p.x + d.x, p.y + d.y}
				if !seen[n] && isOpen(favorite, n) {
					seen[n] = true
					next = append(next, n)
				}
			}
		}
		frontier = next
	}
	return -1
}

func readInput() int {
	b, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil {
		panic(err)
	}
	return n
}
