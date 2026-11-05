package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println("Part 1:", part1())
	fmt.Println("Part 2:", part2())
}

func part1() int {
	return decompressedLength(readInput())
}

func part2() int {
	return decompressedLengthV2(readInput())
}

// decompressedLengthV2 expands markers recursively, counting lengths instead
// of building the output.
func decompressedLengthV2(s string) int {
	total := 0
	for i := 0; i < len(s); {
		if s[i] != '(' {
			total++
			i++
			continue
		}
		var length, times int
		end := strings.IndexByte(s[i:], ')') + i
		fmt.Sscanf(s[i+1:end], "%dx%d", &length, &times)
		total += times * decompressedLengthV2(s[end+1:end+1+length])
		i = end + 1 + length
	}
	return total
}

// decompressedLength expands markers one level only: data inside a marker's
// section is counted as-is.
func decompressedLength(s string) int {
	total := 0
	for i := 0; i < len(s); {
		if s[i] != '(' {
			total++
			i++
			continue
		}
		var length, times int
		end := strings.IndexByte(s[i:], ')') + i
		fmt.Sscanf(s[i+1:end], "%dx%d", &length, &times)
		total += length * times
		i = end + 1 + length
	}
	return total
}

func readInput() string {
	b, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	return strings.Join(strings.Fields(string(b)), "")
}
