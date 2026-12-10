package main

import (
	"fmt"
	"strings"

	"github.com/mjsmith11/AOC/lib/grid"
	"github.com/mjsmith11/AOC/lib/input"
	"github.com/mjsmith11/AOC/lib/types"
)

func main() {
	fmt.Println("Part 1:", part1())
	fmt.Println("Part 2:", part2())
}

// readInput splits the file on blank lines and returns one grid per block.
func readInput() []*grid.Grid {
	var grids []*grid.Grid
	for _, block := range strings.Split(input.Read("input.txt"), "\n\n") {
		var cells [][]byte
		for _, line := range strings.Split(strings.TrimSpace(block), "\n") {
			cells = append(cells, []byte(line))
		}
		grids = append(grids, grid.New(cells))
	}
	return grids
}

func part1() int {
	grids := readInput()
	prod := 1
	for _, g := range grids {
		prod *= countInstructions(g)
	}
	return prod
}

type state struct {
	p     types.Point2D
	steps int
}

func countInstructions(g *grid.Grid) int {
	totalSteps := 0
	robots := g.FindAll(func(b byte) bool {
		return b == '@'
	})
	for _, r := range robots {
		q := make([]state, 0)
		explored := make(map[string]bool)
		q = append(q, state{p: r, steps: 0})
		for len(q) > 0 {
			foundS := false
			s := q[0]
			q = q[1:]

			if _, ok := explored[s.p.String()]; !ok {
				explored[s.p.String()] = true
				myNeighbors := g.Neighbors(s.p.X, s.p.Y, func(b byte) bool {
					return b == '.' || b == 'S'
				})
				for _, n := range myNeighbors {
					if g.At(n.X, n.Y) == 'S' {
						totalSteps += (s.steps + 1)
						foundS = true
						break
					} else {
						q = append(q, state{p: n, steps: s.steps + 1})
					}
				}
			}
			if foundS {
				break
			}

		}
	}
	return totalSteps
}

func part2() int {
	grids := readInput()
	total := 1 // TODO: combine per-grid answers the way the puzzle says
	for _, g := range grids {
		total *= minInstructions(g)
	}
	return total
}

// step applies one instruction to every robot at once. A robot stays put if
// the target cell is a wall or off the grid.
func step(g *grid.Grid, robots []types.Point2D, d grid.Dir) []types.Point2D {
	next := make([]types.Point2D, len(robots))
	for i, r := range robots {
		nx, ny := d.Move(r.X, r.Y)
		if g.InBounds(nx, ny) && g.At(nx, ny) != '#' {
			next[i] = types.Point2D{X: nx, Y: ny}
		} else {
			next[i] = r
		}
	}
	return next
}

// key turns robot positions (in a fixed order) into something usable as a map key.
func key(robots []types.Point2D) string {
	var sb strings.Builder
	for _, r := range robots {
		fmt.Fprintf(&sb, "%d,%d;", r.X, r.Y)
	}
	return sb.String()
}

// allOnShelter reports whether every robot is standing on an 'S'.
func allOnShelter(g *grid.Grid, robots []types.Point2D) bool {
	for _, r := range robots {
		if g.At(r.X, r.Y) != 'S' {
			return false
		}
	}
	return true
}

type broadcastState struct {
	robots       []types.Point2D
	instructions int
}

// minInstructions is the fewest broadcast instructions that put every robot
// on a shelter at the same moment.
func minInstructions(g *grid.Grid) int {
	start := g.FindAll(func(b byte) bool { return b == '@' })
	// TODO: optionally verify here that no two robots share a region.

	seen := map[string]bool{key(start): true}
	q := []broadcastState{{robots: start, instructions: 0}}
	for len(q) > 0 {
		cur := q[0]
		q = q[1:]
		if allOnShelter(g, cur.robots) {
			return cur.instructions
		}

		for _, dir := range grid.Dirs {
			newState := step(g, cur.robots, dir)
			k := key(newState)
			if !seen[k] {
				seen[k] = true
				q = append(q, broadcastState{
					robots:       newState,
					instructions: cur.instructions + 1,
				})
			}
		}
	}
	return -1 // unreachable
}
