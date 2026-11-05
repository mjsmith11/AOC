package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println("Part 1:", part1())
	fmt.Println("Part 2:", part2())
}

func part1() int {
	count := 0
	for _, ip := range readInput() {
		if supportsTLS(ip) {
			count++
		}
	}
	return count
}

func part2() int {
	count := 0
	for _, ip := range readInput() {
		if supportsSSL(ip) {
			count++
		}
	}
	return count
}

func supportsSSL(ip string) bool {
	supernet, hypernet := split(ip)
	for _, s := range supernet {
		for i := 0; i+2 < len(s); i++ {
			if s[i] == s[i+2] && s[i] != s[i+1] {
				bab := string([]byte{s[i+1], s[i], s[i+1]})
				for _, h := range hypernet {
					if strings.Contains(h, bab) {
						return true
					}
				}
			}
		}
	}
	return false
}

// split separates an address into the sequences outside and inside square brackets.
func split(ip string) (supernet, hypernet []string) {
	start := 0
	for i := 0; i < len(ip); i++ {
		switch ip[i] {
		case '[':
			supernet = append(supernet, ip[start:i])
			start = i + 1
		case ']':
			hypernet = append(hypernet, ip[start:i])
			start = i + 1
		}
	}
	supernet = append(supernet, ip[start:])
	return
}

func hasABBA(s string) bool {
	for i := 0; i+3 < len(s); i++ {
		if s[i] != s[i+1] && s[i] == s[i+3] && s[i+1] == s[i+2] {
			return true
		}
	}
	return false
}

func supportsTLS(ip string) bool {
	supernet, hypernet := split(ip)
	for _, h := range hypernet {
		if hasABBA(h) {
			return false
		}
	}
	for _, s := range supernet {
		if hasABBA(s) {
			return true
		}
	}
	return false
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
