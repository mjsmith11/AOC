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
}

func part1() int {
	program := readInput()
	for a := 1; ; a++ {
		if producesClock(program, a) {
			return a
		}
	}
}

type instruction struct {
	op   string
	x, y string
}

// value resolves an operand that is either a register name or an integer.
func value(regs [4]int, s string) int {
	if len(s) == 1 && s[0] >= 'a' && s[0] <= 'd' {
		return regs[s[0]-'a']
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

type snapshot struct {
	pc   int
	regs [4]int
	next int
}

// producesClock runs the program with register a set, and checks that the
// output is 0, 1, 0, 1, ... It succeeds once the machine state repeats at an
// out instruction with the correct output, since the signal then loops
// forever.
func producesClock(program []instruction, a int) bool {
	regs := [4]int{a, 0, 0, 0}
	expected := 0
	seen := make(map[snapshot]bool)

	for pc := 0; pc >= 0 && pc < len(program); {
		ins := program[pc]
		switch ins.op {
		case "cpy":
			regs[ins.y[0]-'a'] = value(regs, ins.x)
		case "inc":
			regs[ins.x[0]-'a']++
		case "dec":
			regs[ins.x[0]-'a']--
		case "jnz":
			if value(regs, ins.x) != 0 {
				pc += value(regs, ins.y)
				continue
			}
		case "out":
			if value(regs, ins.x) != expected {
				return false
			}
			expected = 1 - expected
			snap := snapshot{pc, regs, expected}
			if seen[snap] {
				return true
			}
			seen[snap] = true
		}
		pc++
	}
	return false
}

func readInput() []instruction {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	var program []instruction
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		parts := strings.Fields(scanner.Text())
		if len(parts) == 0 {
			continue
		}
		ins := instruction{op: parts[0], x: parts[1]}
		if len(parts) > 2 {
			ins.y = parts[2]
		}
		program = append(program, ins)
	}
	return program
}
