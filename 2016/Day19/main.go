package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Part 1:", part1())
	fmt.Println("Part 2:", part2())
}

func part1() int {
	return lastElf(readInput())
}

func part2() int {
	return lastElfAcross(readInput())
}

// lastElfAcross steals from the elf directly across the circle. We track the
// elf just before the victim; after each removal the victim pointer only
// needs to advance when an even number of elves remain.
func lastElfAcross(n int) int {
	next := make([]int, n+1)
	for i := 1; i <= n; i++ {
		next[i] = i%n + 1
	}
	before := n / 2 // elf in position n/2 - 1 (elves are numbered from 1)
	for count := n; count > 1; {
		next[before] = next[next[before]]
		count--
		if count%2 == 0 {
			before = next[before]
		}
	}
	return before
}

// lastElf simulates the circle with a "next elf" array: each elf steals from
// the elf to their left, who is then unlinked.
func lastElf(n int) int {
	next := make([]int, n+1)
	for i := 1; i <= n; i++ {
		next[i] = i%n + 1
	}
	elf := 1
	for next[elf] != elf {
		next[elf] = next[next[elf]]
		elf = next[elf]
	}
	return elf
}

func readInput() int {
	b, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil {
		panic(err)
	}
	return n
}
