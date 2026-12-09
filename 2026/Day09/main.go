package main

import (
	"fmt"

	"github.com/mjsmith11/AOC/lib/grid"
)

func main() {
	fmt.Println("Part 1:", part1())
	fmt.Println("Part 2:", part2())
}

// load reads the input and fills in every forced tile.
func load() *puzzle {
	g := &puzzle{grid.Read("input.txt")}
	g.propagate()
	return g
}

func part1() int {
	return load().score()
}

func part2() int {
	g := load()
	g.solve()
	return g.score()
}

func (g *puzzle) solve() bool {
	myX, myY, found := g.FindFirst(func(b byte) bool { return b == '.' })
	if found {
		opts := g.checkLocation(myX, myY)
		candidates := opts.candidates()
		for _, c := range candidates {
			g.Set(myX, myY, c)
			length, closed := g.isCircuit(myX, myY)
			// a closed loop that misses some tiles can never become the answer
			closedTooEarly := closed && !g.usesAllSpots(length)
			if !closedTooEarly && g.solve() {
				return true
			}
			g.Set(myX, myY, '.')
		}
		return false
	}
	// all '.' are filled: start from the first non-wall tile
	x, y, ok := g.FindFirst(func(b byte) bool { return b != '#' })
	if !ok {
		return false
	}
	length, closed := g.isCircuit(x, y)
	return closed && g.usesAllSpots(length)
}

// isPlaced reports whether (x, y) is in bounds and holds a pipe (not '.' or '#').
func (g *puzzle) isPlaced(x, y int) bool {
	if !g.InBounds(x, y) {
		return false
	}
	return g.At(x, y) != '.' && g.At(x, y) != '#'
}

// pipeExits lists the two directions each pipe symbol connects.
var pipeExits = map[byte][2]grid.Dir{
	'|': {grid.Up, grid.Down},
	'-': {grid.Left, grid.Right},
	'F': {grid.Down, grid.Right},
	'J': {grid.Up, grid.Left},
	'7': {grid.Down, grid.Left},
	'L': {grid.Up, grid.Right},
}

// isCircuit walks the pipe starting at (myX, myY). It returns the number of
// tiles visited and whether the walk came back to the start (a closed loop).
// It does not check that the loop covers every tile; compare length to that.
func (g *puzzle) isCircuit(myX, myY int) (int, bool) {
	if !g.isPlaced(myX, myY) {
		return 0, false
	}
	dir := pipeExits[g.At(myX, myY)][0]

	squares := 0
	curX, curY := myX, myY
	for squares == 0 || curX != myX || curY != myY {
		// move and count the new square
		curX, curY = dir.Move(curX, curY)
		squares++

		// bail out on a broken path instead of panicking or looping forever
		if !g.isPlaced(curX, curY) || squares > g.Width()*g.Height() {
			return squares, false
		}

		// leave by whichever end of this pipe we did not enter through
		exits := pipeExits[g.At(curX, curY)]
		switch dir.Opposite() {
		case exits[0]:
			dir = exits[1]
		case exits[1]:
			dir = exits[0]
		default:
			return squares, false // pipe has no opening facing us
		}
	}
	return squares, true
}

// usesAllSpots reports whether a walk of the given length covers every
// non-wall tile.
func (g *puzzle) usesAllSpots(length int) bool {
	return g.Count(func(b byte) bool { return b != '#' }) == length
}

// propagate repeatedly fills every tile whose symbol is forced, until a full
// pass makes no changes.
func (g *puzzle) propagate() {
	progress := true
	for progress {
		progress = false
		for y := range g.Height() {
			for x := range g.Width() {
				options := g.checkLocation(x, y)
				symbol, success := options.forcedSymbol()
				if success {
					progress = true
					g.Set(x, y, symbol)
				}
			}
		}
	}
}

// puzzle is the shared grid plus the pipe-specific logic below.
type puzzle struct {
	*grid.Grid
}

type options struct {
	mustUp    bool
	mustDown  bool
	mustLeft  bool
	mustRight bool
	canUp     bool
	canDown   bool
	canLeft   bool
	canRight  bool
}

func (g *puzzle) score() int {
	sum := 0
	for y := range g.Height() {
		for x := range g.Width() {
			posFactor := 1 + y + 1000*x
			switch g.At(x, y) {
			case '|':
				sum += 2 * posFactor
			case '-':
				sum += 3 * posFactor
			case 'F':
				sum += 5 * posFactor
			case '7':
				sum += 7 * posFactor
			case 'L':
				sum += 11 * posFactor
			case 'J':
				sum += 13 * posFactor
			}
		}
	}
	return sum
}

// look inspects the neighbour of (x, y) in direction dir. can is true if we may
// connect that way (open '.' or a pipe pointing at us); must is true if a pipe
// there points at us.
func (g *puzzle) look(x, y int, dir grid.Dir) (can, must bool) {
	nx, ny := dir.Move(x, y)
	if !g.InBounds(nx, ny) {
		return false, false
	}
	n := g.At(nx, ny)
	if n == '.' {
		return true, false
	}
	exits, isPipe := pipeExits[n]
	if isPipe && (exits[0] == dir.Opposite() || exits[1] == dir.Opposite()) {
		return true, true
	}
	return false, false
}

func (g *puzzle) checkLocation(x, y int) *options {
	o := &options{}
	if !g.InBounds(x, y) || g.At(x, y) != '.' {
		return o
	}
	o.canUp, o.mustUp = g.look(x, y, grid.Up)
	o.canDown, o.mustDown = g.look(x, y, grid.Down)
	o.canLeft, o.mustLeft = g.look(x, y, grid.Left)
	o.canRight, o.mustRight = g.look(x, y, grid.Right)
	return o
}

// forcedSymbol returns the symbol that must go on a tile with these options.
// A symbol is a candidate if it connects to every must direction and uses no
// direction that is not allowed. We only commit when exactly one candidate
// remains. Every '.' is assumed to need a symbol, so a tile with no musts can
// still be forced (e.g. a corner with only two open directions).
func (o *options) forcedSymbol() (byte, bool) {
	c := o.candidates()
	if len(c) != 1 {
		return 0, false
	}
	return c[0], true
}

// candidates returns every symbol that connects to every must direction and
// only uses directions that are allowed.
func (o *options) candidates() []byte {
	must := map[grid.Dir]bool{grid.Up: o.mustUp, grid.Down: o.mustDown, grid.Left: o.mustLeft, grid.Right: o.mustRight}
	can := map[grid.Dir]bool{grid.Up: o.canUp, grid.Down: o.canDown, grid.Left: o.canLeft, grid.Right: o.canRight}

	choices := make([]byte, 0)
	for sym, exits := range pipeExits {
		ok := can[exits[0]] && can[exits[1]]
		for dir, m := range must {
			if m && dir != exits[0] && dir != exits[1] {
				ok = false
			}
		}
		if ok {
			choices = append(choices, sym)
		}
	}
	return choices
}
