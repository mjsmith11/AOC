// Package grid holds a rectangular grid of bytes and the helpers most grid
// puzzles need. Coordinates are (x, y) where x is the column and y is the row.
package grid

import (
	"fmt"

	"github.com/mjsmith11/AOC/lib/input"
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
