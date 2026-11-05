package main

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println("Part 1:", part1())
	fmt.Println("Part 2:", part2())
}

func part1() string {
	return shortestPath(readInput())
}

type state struct {
	x, y int
	path string
}

// open lists the moves allowed from a state, based on the hash of the
// passcode plus the path so far.
func (s state) open(passcode string) []state {
	sum := md5.Sum([]byte(passcode + s.path))
	h := hex.EncodeToString(sum[:])[:4]
	dirs := []struct {
		name   byte
		dx, dy int
	}{{'U', 0, -1}, {'D', 0, 1}, {'L', -1, 0}, {'R', 1, 0}}

	var res []state
	for i, d := range dirs {
		if h[i] < 'b' {
			continue
		}
		nx, ny := s.x+d.dx, s.y+d.dy
		if nx < 0 || nx > 3 || ny < 0 || ny > 3 {
			continue
		}
		res = append(res, state{nx, ny, s.path + string(d.name)})
	}
	return res
}

// shortestPath does a breadth-first search to the vault at (3,3).
func shortestPath(passcode string) string {
	frontier := []state{{0, 0, ""}}
	for len(frontier) > 0 {
		var next []state
		for _, s := range frontier {
			if s.x == 3 && s.y == 3 {
				return s.path
			}
			next = append(next, s.open(passcode)...)
		}
		frontier = next
	}
	return ""
}

// part2 explores every path (they end on first reaching the vault) and
// returns the length of the longest one that gets there.
func part2() int {
	passcode := readInput()
	longest := 0
	frontier := []state{{0, 0, ""}}
	for len(frontier) > 0 {
		var next []state
		for _, s := range frontier {
			if s.x == 3 && s.y == 3 {
				longest = len(s.path)
				continue
			}
			next = append(next, s.open(passcode)...)
		}
		frontier = next
	}
	return longest
}

func readInput() string {
	b, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	return strings.TrimSpace(string(b))
}
