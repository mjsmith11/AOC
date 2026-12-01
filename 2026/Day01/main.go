package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
)

func main() {
	fmt.Println("Part 1:", run(top3))
	fmt.Println("Part 2:", run(bottom3))
}

func run(picker func(map[int64]int) (int64, int64, int64)) int64 {
	inp := readInput()
	counts := count(inp)
	a, b, c := picker(counts)
	return a * b * c
}

func top3(counts map[int64]int) (int64, int64, int64) {
	var k1 int64 = 0
	var k2 int64 = 0
	var k3 int64 = 0
	v1 := 0
	v2 := 0
	v3 := 0
	for k, v := range counts {
		if v >= v1 {
			k3 = k2
			v3 = v2
			k2 = k1
			v2 = v1
			k1 = k
			v1 = v
		} else if v >= v2 {
			k3 = k2
			v3 = v2
			k2 = k
			v2 = v
		} else if v >= v3 {
			k3 = k
			v3 = v
		}
	}
	return k1, k2, k3
}

func bottom3(counts map[int64]int) (int64, int64, int64) {
	var k1 int64 = 0
	var k2 int64 = 0
	var k3 int64 = 0
	v1 := math.MaxInt64
	v2 := math.MaxInt64
	v3 := math.MaxInt64
	for k, v := range counts {
		if v <= v1 {
			k3 = k2
			v3 = v2
			k2 = k1
			v2 = v1
			k1 = k
			v1 = v
		} else if v <= v2 {
			k3 = k2
			v3 = v2
			k2 = k
			v2 = v
		} else if v <= v3 {
			k3 = k
			v3 = v
		}
	}
	return k1, k2, k3
}

func count(nums []int64) map[int64]int {
	counts := make(map[int64]int)
	for _, n := range nums {
		counts[n]++
	}
	return counts
}

func readInput() []int64 {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	a := make([]int64, 0)

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		str := scanner.Text()
		id, err := strconv.ParseInt(str, 10, 32)
		if err != nil {
			panic(err)
		}

		a = append(a, id)
	}
	return a
}
