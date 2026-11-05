package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println("Part 1:", part1())
	fmt.Println("Part 2:", part2())
}

type node struct {
	x, y              int
	size, used, avail int
}

func part1() int {
	nodes := readInput()
	pairs := 0
	for i, a := range nodes {
		if a.used == 0 {
			continue
		}
		for j, b := range nodes {
			if i != j && a.used <= b.avail {
				pairs++
			}
		}
	}
	return pairs
}

func part2() int {
	return fewestMoves(readInput())
}

type point struct{ x, y int }

type search struct{ empty, goal point }

// fewestMoves treats the grid as a sliding puzzle: the only useful move is
// shifting data into the empty node, which moves the "hole" instead. Nodes
// whose data won't fit in the empty node are walls. We search over the hole
// position and the goal data position.
func fewestMoves(nodes []node) int {
	var empty point
	var emptySize, maxX int
	for _, n := range nodes {
		if n.used == 0 {
			empty = point{n.x, n.y}
			emptySize = n.size
		}
		if n.x > maxX {
			maxX = n.x
		}
	}

	wall := make(map[point]bool)
	exists := make(map[point]bool)
	for _, n := range nodes {
		p := point{n.x, n.y}
		exists[p] = true
		if n.used > emptySize {
			wall[p] = true
		}
	}

	start := search{empty, point{maxX, 0}}
	seen := map[search]bool{start: true}
	frontier := []search{start}
	for steps := 0; len(frontier) > 0; steps++ {
		var next []search
		for _, s := range frontier {
			if s.goal == (point{0, 0}) {
				return steps
			}
			for _, d := range []point{{0, 1}, {1, 0}, {0, -1}, {-1, 0}} {
				to := point{s.empty.x + d.x, s.empty.y + d.y}
				if !exists[to] || wall[to] {
					continue
				}
				n := search{to, s.goal}
				if to == s.goal {
					n.goal = s.empty
				}
				if !seen[n] {
					seen[n] = true
					next = append(next, n)
				}
			}
		}
		frontier = next
	}
	return -1
}

func readInput() []node {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	var nodes []node
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "/dev/grid/") {
			continue
		}
		var n node
		var pct int
		fmt.Sscanf(line, "/dev/grid/node-x%d-y%d %dT %dT %dT %d%%", &n.x, &n.y, &n.size, &n.used, &n.avail, &pct)
		nodes = append(nodes, n)
	}
	return nodes
}
