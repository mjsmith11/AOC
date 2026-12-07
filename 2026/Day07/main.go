package main

import (
	"fmt"
	"math"
	"regexp"
	"strconv"

	"github.com/mjsmith11/AOC/lib/input"
	"github.com/mjsmith11/AOC/lib/types"
)

var (
	absoluteRe = regexp.MustCompile(`^(\w+) is at (-?\d+),(-?\d+)$`)
	relativeRe = regexp.MustCompile(`^(\w+) is ([+-]\d+),([+-]\d+) from (\w+)$`)
	midpointRe = regexp.MustCompile(`^(\w+) is between (\w+) and (\w+)$`)
)

func main() {
	fmt.Println("Part 1:", part1())
	fmt.Println("Part 2:", part2())
}

func part1() string {
	inp := readInput()
	return resolve("SHOVEL", inp).String()
}

// part2 finds the point named "X". It can't be resolved forwards because it is
// never defined, only referred to. Instead every input line is treated as an
// equation, and they are all solved together (see solve.go).
func part2() string {
	inp := readInput()
	// The x and y coordinates never affect each other, so solve them separately.
	// "X" is the point's name in both calls, not the x coordinate.
	x, okX := solve(inp, xAxis, "X")
	y, okY := solve(inp, yAxis, "X")
	if !okX || !okY {
		return "X not solved yet"
	}
	return types.NewPoint2D(int(math.Round(x)), int(math.Round(y))).String()
}

type resolver interface {
	// Equation expresses this definition of name along one axis.
	Equation(name string, ax axis) equation
	Resolve(map[string][]resolver) types.Point2D
}

// resolve uses the last definition of name.
func resolve(name string, pts map[string][]resolver) types.Point2D {
	defs := pts[name]
	if len(defs) == 0 {
		panic(fmt.Sprintf("%q is never defined", name))
	}
	return defs[len(defs)-1].Resolve(pts)
}

type absolute struct {
	location types.Point2D
}

func (a *absolute) Resolve(_ map[string][]resolver) types.Point2D {
	return a.location
}

type relative struct {
	waypointName string
	dX           int
	dY           int
}

func (r *relative) Resolve(pts map[string][]resolver) types.Point2D {
	waypoint := resolve(r.waypointName, pts)
	return *types.NewPoint2D(waypoint.X+r.dX, waypoint.Y+r.dY)
}

type midpoint struct {
	endpointAName string
	endpointBName string
}

func (m *midpoint) Resolve(pts map[string][]resolver) types.Point2D {
	endpointA := resolve(m.endpointAName, pts)
	endpointB := resolve(m.endpointBName, pts)
	x := (endpointA.X + endpointB.X) / 2
	y := (endpointA.Y + endpointB.Y) / 2
	return *types.NewPoint2D(x, y)
}

func readInput() map[string][]resolver {
	return input.ParseToMultiMap("input.txt", parseLine)
}

// parseLine panics unless the line matches exactly one of the regexes.
func parseLine(line string) (string, resolver) {
	var name string
	var r resolver
	matches := 0

	if m := absoluteRe.FindStringSubmatch(line); m != nil {
		matches++
		name = m[1]
		r = &absolute{location: *types.NewPoint2D(atoi(m[2]), atoi(m[3]))}
	}
	if m := relativeRe.FindStringSubmatch(line); m != nil {
		matches++
		name = m[1]
		r = &relative{waypointName: m[4], dX: atoi(m[2]), dY: atoi(m[3])}
	}
	if m := midpointRe.FindStringSubmatch(line); m != nil {
		matches++
		name = m[1]
		r = &midpoint{endpointAName: m[2], endpointBName: m[3]}
	}

	if matches != 1 {
		panic(fmt.Sprintf("line %q matched %d patterns, want 1", line, matches))
	}
	return name, r
}

func atoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}
