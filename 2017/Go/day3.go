package main

import "math"

const day3Input = 265149

// day3 returns the Manhattan distance from square n to square 1 in the spiral.
func day3() int {
	return spiralDistance(day3Input)
}

// day3Part2 returns the first value written in the stress-test spiral that is
// larger than the puzzle input.
func day3Part2() int {
	return firstSpiralSumAbove(day3Input)
}

// spiralDistance works out the ring square n sits on, then how far along that
// ring's side it is from the middle of the side.
func spiralDistance(n int) int {
	if n == 1 {
		return 0
	}
	// ring k holds the squares up to (2k+1)^2
	ring := int(math.Ceil((math.Sqrt(float64(n)) - 1) / 2))
	side := 2 * ring
	// offset of n from the middle of its side, in 0..ring
	offset := (n - (2*ring-1)*(2*ring-1)) % side
	return ring + int(math.Abs(float64(offset-ring)))
}

// firstSpiralSumAbove walks the spiral writing the sum of all eight neighbours
// into each new square and returns the first value greater than limit.
func firstSpiralSumAbove(limit int) int {
	type pos struct{ x, y int }
	grid := map[pos]int{{0, 0}: 1}
	x, y := 0, 0
	dx, dy := 1, 0
	for {
		x, y = x+dx, y+dy

		sum := 0
		for nx := -1; nx <= 1; nx++ {
			for ny := -1; ny <= 1; ny++ {
				sum += grid[pos{x + nx, y + ny}]
			}
		}
		if sum > limit {
			return sum
		}
		grid[pos{x, y}] = sum

		// turn left when the square to our left is empty
		if grid[pos{x - dy, y + dx}] == 0 {
			dx, dy = -dy, dx
		}
	}
}
