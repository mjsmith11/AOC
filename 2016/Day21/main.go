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

func part1() string {
	return scramble("abcdefgh", readInput())
}

// part2 finds the password that scrambles to "fbgdceah". For length 8 the
// scrambling is a bijection, so trying every permutation finds exactly one.
func part2() string {
	ops := readInput()
	target := "fbgdceah"
	var result string
	permute([]byte("abcdefgh"), 0, func(p []byte) bool {
		if scramble(string(p), ops) == target {
			result = string(p)
			return true
		}
		return false
	})
	return result
}

// permute calls visit with every permutation of p, stopping when visit
// returns true.
func permute(p []byte, k int, visit func([]byte) bool) bool {
	if k == len(p) {
		return visit(p)
	}
	for i := k; i < len(p); i++ {
		p[k], p[i] = p[i], p[k]
		if permute(p, k+1, visit) {
			return true
		}
		p[k], p[i] = p[i], p[k]
	}
	return false
}

// scramble applies each operation in order to the password.
func scramble(password string, operations []string) string {
	p := []byte(password)
	for _, op := range operations {
		var x, y int
		var a, b string
		switch {
		case strings.HasPrefix(op, "swap position"):
			fmt.Sscanf(op, "swap position %d with position %d", &x, &y)
			p[x], p[y] = p[y], p[x]
		case strings.HasPrefix(op, "swap letter"):
			fmt.Sscanf(op, "swap letter %1s with letter %1s", &a, &b)
			for i := range p {
				if p[i] == a[0] {
					p[i] = b[0]
				} else if p[i] == b[0] {
					p[i] = a[0]
				}
			}
		case strings.HasPrefix(op, "rotate left"):
			fmt.Sscanf(op, "rotate left %d", &x)
			p = rotateRight(p, -x)
		case strings.HasPrefix(op, "rotate right"):
			fmt.Sscanf(op, "rotate right %d", &x)
			p = rotateRight(p, x)
		case strings.HasPrefix(op, "rotate based"):
			fmt.Sscanf(op, "rotate based on position of letter %1s", &a)
			i := strings.IndexByte(string(p), a[0])
			steps := 1 + i
			if i >= 4 {
				steps++
			}
			p = rotateRight(p, steps)
		case strings.HasPrefix(op, "reverse"):
			fmt.Sscanf(op, "reverse positions %d through %d", &x, &y)
			for i, j := x, y; i < j; i, j = i+1, j-1 {
				p[i], p[j] = p[j], p[i]
			}
		case strings.HasPrefix(op, "move"):
			fmt.Sscanf(op, "move position %d to position %d", &x, &y)
			c := p[x]
			rest := append(append([]byte{}, p[:x]...), p[x+1:]...)
			p = append(append(append([]byte{}, rest[:y]...), c), rest[y:]...)
		}
	}
	return string(p)
}

func rotateRight(p []byte, n int) []byte {
	l := len(p)
	n = ((n % l) + l) % l
	res := make([]byte, l)
	for i := range p {
		res[(i+n)%l] = p[i]
	}
	return res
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
