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

func part1() string {
	return decode(readInput(), true)
}

func part2() string {
	return decode(readInput(), false)
}

// decode picks the most (or least) common character in each column.
// Ties are broken alphabetically.
func decode(lines []string, mostCommon bool) string {
	msg := ""
	for col := 0; col < len(lines[0]); col++ {
		counts := make(map[byte]int)
		for _, line := range lines {
			counts[line[col]]++
		}
		var best byte
		found := false
		for c, n := range counts {
			better := n > counts[best]
			if !mostCommon {
				better = n < counts[best]
			}
			if !found || better || (n == counts[best] && c < best) {
				best, found = c, true
			}
		}
		msg += string(best)
	}
	return msg
}

func readInput() []string {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	var lines []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if scanner.Text() != "" {
			lines = append(lines, scanner.Text())
		}
	}
	return lines
}
