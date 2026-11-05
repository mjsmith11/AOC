package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

const maxIP = 4294967295

func main() {
	fmt.Println("Part 1:", part1())
	fmt.Println("Part 2:", part2())
}

type ipRange struct{ lo, hi int }

func part1() int {
	return lowestAllowed(readInput())
}

func part2() int {
	return countAllowed(readInput(), maxIP)
}

// countAllowed sweeps the sorted ranges and adds up the gaps between them.
func countAllowed(ranges []ipRange, max int) int {
	sort.Slice(ranges, func(i, j int) bool { return ranges[i].lo < ranges[j].lo })
	allowed := 0
	candidate := 0 // lowest IP not yet known to be blocked
	for _, r := range ranges {
		if r.lo > candidate {
			allowed += r.lo - candidate
		}
		if r.hi+1 > candidate {
			candidate = r.hi + 1
		}
	}
	if candidate <= max {
		allowed += max - candidate + 1
	}
	return allowed
}

// lowestAllowed sweeps the sorted ranges, tracking the lowest IP not yet
// covered.
func lowestAllowed(ranges []ipRange) int {
	sort.Slice(ranges, func(i, j int) bool { return ranges[i].lo < ranges[j].lo })
	candidate := 0
	for _, r := range ranges {
		if r.lo > candidate {
			break
		}
		if r.hi+1 > candidate {
			candidate = r.hi + 1
		}
	}
	return candidate
}

func readInput() []ipRange {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	var ranges []ipRange
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if scanner.Text() == "" {
			continue
		}
		var r ipRange
		fmt.Sscanf(scanner.Text(), "%d-%d", &r.lo, &r.hi)
		ranges = append(ranges, r)
	}
	return ranges
}
