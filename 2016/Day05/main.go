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

func part1() string {
	doorID := readInput()
	password := ""
	for i := 0; len(password) < 8; i++ {
		hash := hashOf(doorID, i)
		if strings.HasPrefix(hash, "00000") {
			password += string(hash[5])
		}
	}
	return password
}

func part2() string {
	doorID := readInput()
	password := make([]byte, 8)
	filled := 0
	for i := 0; filled < 8; i++ {
		hash := hashOf(doorID, i)
		if !strings.HasPrefix(hash, "00000") {
			continue
		}
		pos := hash[5]
		if pos < '0' || pos > '7' || password[pos-'0'] != 0 {
			continue
		}
		password[pos-'0'] = hash[6]
		filled++
	}
	return string(password)
}

func hashOf(doorID string, index int) string {
	sum := md5.Sum([]byte(doorID + strconv.Itoa(index)))
	return hex.EncodeToString(sum[:])
}

func readInput() string {
	b, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	return strings.TrimSpace(string(b))
}
