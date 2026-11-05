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
	return run(readInput(), [4]int{})[0]
}

func part2() int {
	return run(readInput(), [4]int{c: 1})[0]
}

// register indexes
const c = 2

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

// run executes the program and returns the final registers.
func run(program []instruction, regs [4]int) [4]int {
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
		}
		pc++
	}
	return regs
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
