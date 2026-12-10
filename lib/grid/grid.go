// Package grid holds a rectangular grid of bytes and the helpers most grid
// puzzles need. Coordinates are (x, y) where x is the column and y is the row.
package grid

import (
	"fmt"

	"github.com/mjsmith11/AOC/lib/input"
	"github.com/mjsmith11/AOC/lib/types"
)

// Grid is a rectangular grid of characters, stored row by row.
type Grid struct {
	Cells [][]byte
}

// New wraps existing rows. The rows are not copied.
func New(cells [][]byte) *Grid {
	return &Grid{Cells: cells}
}

// Read loads a file as a grid, one row per line.
func Read(path string) *Grid {
	lines := input.Lines(path)
	cells := make([][]byte, len(lines))
	for i, line := range lines {
		cells[i] = []byte(line)
	}
	return New(cells)
}

// Width is the number of columns.
func (g *Grid) Width() int {
	if len(g.Cells) == 0 {
		return 0
	}
	return len(g.Cells[0])
}

// Height is the number of rows.
func (g *Grid) Height() int {
	return len(g.Cells)
}

// InBounds reports whether (x, y) is inside the grid.
func (g *Grid) InBounds(x, y int) bool {
	return x >= 0 && y >= 0 && x < g.Width() && y < g.Height()
}

// At returns the character at (x, y). It panics if out of bounds.
func (g *Grid) At(x, y int) byte {
	return g.Cells[y][x]
}

// Set writes a character at (x, y). It panics if out of bounds.
func (g *Grid) Set(x, y int, b byte) {
	g.Cells[y][x] = b
}

// FindFirst returns the first position (row by row) whose character satisfies match.
func (g *Grid) FindFirst(match func(byte) bool) (x, y int, ok bool) {
	for y := range g.Height() {
		for x := range g.Width() {
			if match(g.At(x, y)) {
				return x, y, true
			}
		}
	}
	return 0, 0, false
}

// FindAll returns every position (row by row) whose character satisfies match.
func (g *Grid) FindAll(match func(byte) bool) []types.Point2D {
	var out []types.Point2D
	for y := range g.Height() {
		for x := range g.Width() {
			if match(g.At(x, y)) {
				out = append(out, types.Point2D{X: x, Y: y})
			}
		}
	}
	return out
}

// Neighbors returns the in-bounds positions directly above, below, left and
// right of (x, y) whose character satisfies match, in the order of Dirs.
func (g *Grid) Neighbors(x, y int, match func(byte) bool) []types.Point2D {
	out := make([]types.Point2D, 0, 4)
	for _, d := range Dirs {
		nx, ny := d.Move(x, y)
		if g.InBounds(nx, ny) && match(g.At(nx, ny)) {
			out = append(out, types.Point2D{X: nx, Y: ny})
		}
	}
	return out
}

// Neighbors8 is like Neighbors but also includes the four diagonals.
func (g *Grid) Neighbors8(x, y int, match func(byte) bool) []types.Point2D {
	out := make([]types.Point2D, 0, 8)
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if (dx != 0 || dy != 0) && g.InBounds(x+dx, y+dy) && match(g.At(x+dx, y+dy)) {
				out = append(out, types.Point2D{X: x + dx, Y: y + dy})
			}
		}
	}
	return out
}

// Count returns how many characters satisfy match.
func (g *Grid) Count(match func(byte) bool) int {
	n := 0
	for y := range g.Height() {
		for x := range g.Width() {
			if match(g.At(x, y)) {
				n++
			}
		}
	}
	return n
}

// Clone returns a deep copy of the grid.
func (g *Grid) Clone() *Grid {
	cells := make([][]byte, len(g.Cells))
	for i, row := range g.Cells {
		cells[i] = append([]byte(nil), row...)
	}
	return New(cells)
}

// Print writes the grid to stdout, one row per line.
func (g *Grid) Print() {
	for _, row := range g.Cells {
		fmt.Println(string(row))
	}
}
