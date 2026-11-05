package main

import (
	"bufio"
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
	count := 0
	for _, t := range readInput() {
		if isTriangle(t) {
			count++
		}
	}
	return count
}

// part2 reads the numbers vertically: each group of three rows forms
// three triangles, one per column.
func part2() int {
	rows := readInput()
	count := 0
	for i := 0; i+2 < len(rows); i += 3 {
		for c := 0; c < 3; c++ {
			if isTriangle([3]int{rows[i][c], rows[i+1][c], rows[i+2][c]}) {
				count++
			}
		}
	}
	return count
}

func isTriangle(t [3]int) bool {
	return t[0]+t[1] > t[2] && t[0]+t[2] > t[1] && t[1]+t[2] > t[0]
}

func readInput() [][3]int {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	var res [][3]int
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 0 {
			continue
		}
		var t [3]int
		for i := 0; i < 3; i++ {
			n, err := strconv.Atoi(fields[i])
			if err != nil {
				panic(err)
			}
			t[i] = n
		}
		res = append(res, t)
	}
	return res
}
