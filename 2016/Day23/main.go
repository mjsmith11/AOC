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
	return run(readInput(), [4]int{a: 7})[a]
}

func part2() int {
	return run(readInput(), [4]int{a: 12})[a]
}

// register indexes
const a = 0

type instruction struct {
	op   string
	x, y string
}

// isRegister reports whether an operand is a register name.
func isRegister(s string) bool {
	return len(s) == 1 && s[0] >= 'a' && s[0] <= 'd'
}

// value resolves an operand that is either a register name or an integer.
func value(regs [4]int, s string) int {
	if isRegister(s) {
		return regs[s[0]-'a']
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

// toggle flips an instruction as described by tgl.
func toggle(ins *instruction) {
	switch ins.op {
	case "inc":
		ins.op = "dec"
	case "dec", "tgl":
		ins.op = "inc"
	case "jnz":
		ins.op = "cpy"
	case "cpy":
		ins.op = "jnz"
	}
}

// tryMultiply recognises the six-instruction multiplication loop
//
//	cpy B C / inc A / dec C / jnz C -2 / dec D / jnz D -5
//
// and applies its effect (A += B*D, C = D = 0) in one step. It reports
// whether the pattern matched.
func tryMultiply(program []instruction, pc int, regs *[4]int) bool {
	if pc+5 >= len(program) {
		return false
	}
	p := program[pc : pc+6]
	if p[0].op != "cpy" || p[1].op != "inc" || p[2].op != "dec" || p[3].op != "jnz" ||
		p[4].op != "dec" || p[5].op != "jnz" {
		return false
	}
	b, c, acc, d := p[0].x, p[0].y, p[1].x, p[4].x
	if !isRegister(c) || !isRegister(acc) || !isRegister(d) ||
		c == acc || c == d || acc == d ||
		p[2].x != c || p[3].x != c || p[3].y != "-2" ||
		p[5].x != d || p[5].y != "-5" {
		return false
	}
	regs[acc[0]-'a'] += value(*regs, b) * regs[d[0]-'a']
	regs[c[0]-'a'] = 0
	regs[d[0]-'a'] = 0
	return true
}

// run executes the program and returns the final registers. The program is
// copied first because tgl modifies it.
func run(original []instruction, regs [4]int) [4]int {
	program := make([]instruction, len(original))
	copy(program, original)

	for pc := 0; pc >= 0 && pc < len(program); {
		if tryMultiply(program, pc, &regs) {
			pc += 6
			continue
		}
		ins := program[pc]
		switch ins.op {
		case "cpy":
			// skip invalid instructions (destination must be a register)
			if isRegister(ins.y) {
				regs[ins.y[0]-'a'] = value(regs, ins.x)
			}
		case "inc":
			if isRegister(ins.x) {
				regs[ins.x[0]-'a']++
			}
		case "dec":
			if isRegister(ins.x) {
				regs[ins.x[0]-'a']--
			}
		case "jnz":
			if value(regs, ins.x) != 0 {
				pc += value(regs, ins.y)
				continue
			}
		case "tgl":
			if target := pc + value(regs, ins.x); target >= 0 && target < len(program) {
				toggle(&program[target])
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
