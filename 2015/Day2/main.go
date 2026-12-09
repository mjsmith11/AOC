package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/mjsmith11/AOC/lib/input"
)

func main() {
	boxes := input.Parse("input.txt", parseBox)
	paper, ribbon := 0, 0
	for _, b := range boxes {
		paper += b.paper()
		ribbon += b.ribbon()
	}
	fmt.Println("Part 1:", paper)
	fmt.Println("Part 2:", ribbon)
}

// box holds the three dimensions sorted smallest to largest.
type box [3]int

// parseBox reads a line like "2x3x4".
func parseBox(line string) box {
	parts := strings.Split(line, "x")
	var b box
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			panic(err)
		}
		b[i] = n
	}
	slices.Sort(b[:])
	return b
}

// paper is the surface area plus the area of the smallest side.
func (b box) paper() int {
	l, w, h := b[0], b[1], b[2]
	return 2*l*w + 2*w*h + 2*h*l + l*w
}

// ribbon is the smallest face perimeter plus the volume for the bow.
func (b box) ribbon() int {
	return 2*(b[0]+b[1]) + b[0]*b[1]*b[2]
}
