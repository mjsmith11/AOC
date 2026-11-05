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

type point struct{ x, y int }

func part1() int {
	grid := readInput()
	dist := distances(grid)
	return shortestRoute(dist, false)
}

func part2() int {
	return shortestRoute(distances(readInput()), true)
}

// distances finds the shortest path length between every pair of numbered
// locations using a breadth-first search from each one.
func distances(grid []string) [][]int {
	locations := make(map[int]point)
	for y, row := range grid {
		for x, c := range row {
			if c >= '0' && c <= '9' {
				locations[int(c-'0')] = point{x, y}
			}
		}
	}

	n := len(locations)
	dist := make([][]int, n)
	for i := range dist {
		dist[i] = make([]int, n)
		seen := map[point]int{locations[i]: 0}
		queue := []point{locations[i]}
		for len(queue) > 0 {
			p := queue[0]
			queue = queue[1:]
			for _, d := range []point{{0, 1}, {1, 0}, {0, -1}, {-1, 0}} {
				q := point{p.x + d.x, p.y + d.y}
				if _, ok := seen[q]; ok || grid[q.y][q.x] == '#' {
					continue
				}
				seen[q] = seen[p] + 1
				queue = append(queue, q)
			}
		}
		for j := 0; j < n; j++ {
			dist[i][j] = seen[locations[j]]
		}
	}
	return dist
}

// shortestRoute tries every order of visiting the non-zero locations,
// optionally returning to location 0 at the end.
func shortestRoute(dist [][]int, returnHome bool) int {
	n := len(dist)
	best := -1
	order := make([]int, 0, n)
	used := make([]bool, n)
	var search func(cur, total int)
	search = func(cur, total int) {
		if len(order) == n-1 {
			if returnHome {
				total += dist[cur][0]
			}
			if best == -1 || total < best {
				best = total
			}
			return
		}
		for next := 1; next < n; next++ {
			if used[next] {
				continue
			}
			used[next] = true
			order = append(order, next)
			search(next, total+dist[cur][next])
			order = order[:len(order)-1]
			used[next] = false
		}
	}
	search(0, 0)
	return best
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
