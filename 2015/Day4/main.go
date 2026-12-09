package main

import (
	"crypto/md5"
	"fmt"
	"strconv"
)

const key = "bgvyzdsv"

func main() {
	fmt.Println("Part 1:", lowestNumber(key, 5))
	fmt.Println("Part 2:", lowestNumber(key, 6))
}

// lowestNumber returns the smallest positive number n such that the MD5 hash of
// key followed by n in decimal starts with at least zeroes zero hex digits.
func lowestNumber(key string, zeroes int) int {
	for n := 1; ; n++ {
		if hasLeadingZeroes(md5.Sum([]byte(key+strconv.Itoa(n))), zeroes) {
			return n
		}
	}
}

// hasLeadingZeroes reports whether the hash's hex form starts with zeroes zeros.
// Each byte is two hex digits, so check whole bytes and then half of the next.
func hasLeadingZeroes(hash [md5.Size]byte, zeroes int) bool {
	for i := range zeroes / 2 {
		if hash[i] != 0 {
			return false
		}
	}
	if zeroes%2 == 1 {
		return hash[zeroes/2]>>4 == 0
	}
	return true
}
