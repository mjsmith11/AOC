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

type disc struct {
	positions int
	start     int
}

func part1() int {
	return firstTime(readInput())
}

func part2() int {
	return firstTime(append(readInput(), disc{positions: 11, start: 0}))
}

// firstTime finds the earliest press time for which every disc is at
// position 0 when the capsule reaches it. Once discs i are satisfied, the
// answer repeats with a period equal to the product of their sizes, so each
// new disc is solved by stepping in that period.
func firstTime(discs []disc) int {
	t, step := 0, 1
	for i, d := range discs {
		for (d.start+t+i+1)%d.positions != 0 {
			t += step
		}
		step *= d.positions
	}
	return t
}

func readInput() []disc {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	var discs []disc
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if scanner.Text() == "" {
			continue
		}
		var num, positions, start int
		fmt.Sscanf(scanner.Text(), "Disc #%d has %d positions; at time=0, it is at position %d.", &num, &positions, &start)
		discs = append(discs, disc{positions, start})
	}
	return discs
}
