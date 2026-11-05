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

func part1() string {
	return checksum(fill(readInput(), 272))
}

func part2() string {
	return checksum(fill(readInput(), 35651584))
}

// fill extends the data with the modified dragon curve until it reaches the
// given length, then truncates it.
func fill(data string, length int) string {
	a := []byte(data)
	for len(a) < length {
		n := len(a)
		a = append(a, '0')
		for i := n - 1; i >= 0; i-- {
			if a[i] == '0' {
				a = append(a, '1')
			} else {
				a = append(a, '0')
			}
		}
	}
	return string(a[:length])
}

func checksum(data string) string {
	for len(data)%2 == 0 {
		next := make([]byte, len(data)/2)
		for i := range next {
			if data[2*i] == data[2*i+1] {
				next[i] = '1'
			} else {
				next[i] = '0'
			}
		}
		data = string(next)
	}
	return data
}

func readInput() string {
	b, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	return strings.TrimSpace(string(b))
}
