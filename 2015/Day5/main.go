package main

import (
	"fmt"
	"strings"

	"github.com/mjsmith11/AOC/lib/input"
)

func main() {
	lines := input.Lines("input.txt")
	fmt.Println("Part 1:", countNice(lines, isNice1))
	fmt.Println("Part 2:", countNice(lines, isNice2))
}

func countNice(lines []string, nice func(string) bool) int {
	count := 0
	for _, s := range lines {
		if nice(s) {
			count++
		}
	}
	return count
}

// isNice1: at least three vowels, a letter twice in a row, and none of
// ab, cd, pq, xy.
func isNice1(s string) bool {
	for _, bad := range []string{"ab", "cd", "pq", "xy"} {
		if strings.Contains(s, bad) {
			return false
		}
	}
	vowels := 0
	double := false
	for i := range len(s) {
		if strings.IndexByte("aeiou", s[i]) >= 0 {
			vowels++
		}
		if i > 0 && s[i] == s[i-1] {
			double = true
		}
	}
	return vowels >= 3 && double
}

// isNice2: a pair of letters that appears twice without overlapping, and a
// letter that repeats with exactly one letter between.
func isNice2(s string) bool {
	pair := false
	repeat := false
	for i := range len(s) {
		// the pair starting at i, searched for again from i+2 so they don't overlap
		if i+1 < len(s) && strings.Contains(s[i+2:], s[i:i+2]) {
			pair = true
		}
		if i+2 < len(s) && s[i] == s[i+2] {
			repeat = true
		}
	}
	return pair && repeat
}
