package main

import (
	"fmt"
)

func main() {
	fmt.Println("Part 1:", part1("fbgqtsvj", 1387, 16))
	fmt.Println("Part 2:", part2("fbgqtsvj", 1387+100000000000000, 16))

}

func part1(seed string, start, length int) string {
	str := seed
	n := 1
	for len(str) < (start + length) {
		last := n - 1
		first := last + n - 1
		for i := first; i >= last; i-- {
			str = str + string(str[i])
		}
		n++
	}
	return str[start-1 : start-1+length]
}

func part2(seed string, start, length int) string {
	firstNeededIndex := start - 1
	stopCondition := firstNeededIndex + length
	res := ""
	for i := firstNeededIndex; i < stopCondition; i++ {
		res = res + findIndex(seed, i)
	}

	return res
}

func findIndex(seed string, ind int) string {
	if ind < len(seed) {
		return string(seed[ind])
	}
	nAdded, blockStart := findN(len(seed), ind) // step where we added this
	offset := ind - blockStart
	srcFirst := 2*nAdded - 2
	return findIndex(seed, srcFirst-offset)
}

// find the step where the index was added
func findN(lenSeed, ind int) (int, int) {
	min := 1
	max := 100000000

	for min <= max {
		mid := min + (max-min)/2
		blockStart := lenSeed + (mid-1)*mid/2
		lowEnough := blockStart <= ind
		highEnough := ind < blockStart+mid
		if highEnough && lowEnough {
			return mid, blockStart
		} else if highEnough {
			// too high
			max = mid - 1
		} else if lowEnough {
			min = mid + 1
		} else {
			panic("Search failed")
		}
	}
	return -1, -1
}
