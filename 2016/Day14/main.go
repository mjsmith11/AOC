package main

import (
	"crypto/md5"
	"encoding/hex"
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
	return indexOfKey(readInput(), 64, 0)
}

func part2() int {
	return indexOfKey(readInput(), 64, 2016)
}

// indexOfKey returns the index that produces the nth one-time pad key.
// Each hash is re-hashed `stretch` extra times (key stretching).
func indexOfKey(salt string, n, stretch int) int {
	cache := make(map[int]string)
	hashAt := func(i int) string {
		if h, ok := cache[i]; ok {
			return h
		}
		sum := md5.Sum([]byte(salt + strconv.Itoa(i)))
		h := hex.EncodeToString(sum[:])
		for k := 0; k < stretch; k++ {
			sum = md5.Sum([]byte(h))
			h = hex.EncodeToString(sum[:])
		}
		cache[i] = h
		return h
	}

	found := 0
	for i := 0; ; i++ {
		c, ok := firstTriple(hashAt(i))
		if !ok {
			continue
		}
		five := strings.Repeat(string(c), 5)
		for j := i + 1; j <= i+1000; j++ {
			if strings.Contains(hashAt(j), five) {
				found++
				if found == n {
					return i
				}
				break
			}
		}
	}
}

// firstTriple returns the first character that appears three times in a row.
func firstTriple(s string) (byte, bool) {
	for i := 0; i+2 < len(s); i++ {
		if s[i] == s[i+1] && s[i] == s[i+2] {
			return s[i], true
		}
	}
	return 0, false
}

func readInput() string {
	b, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	return strings.TrimSpace(string(b))
}
