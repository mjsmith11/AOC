package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/mjsmith11/AOC/lib/input"
	"github.com/mjsmith11/AOC/lib/interval"
)

func main() {
	fmt.Println("Part 1:", part1())
	fmt.Println("Part 2:", part2())
}

func part1() int {
	c := NewComputer(2026, readInput())
	return c.run()
}

const wide = 1_000_000_000_000_000

// condTrueRange returns the interval of acc values for which inst's condition holds.
// No condition => everything.
func condTrueRange(inst instruction) interval.Range {
	switch inst.condOp {
	case "":
		return interval.Range{Lo: -wide, Hi: wide}
	case lt:
		return interval.Range{Lo: -wide, Hi: inst.condRight - 1}
	case gt:
		return interval.Range{Lo: inst.condRight + 1, Hi: wide}
	}
	panic("unknown condition operator: " + string(inst.condOp))
}

// condFalseRange returns the interval of acc values for which inst's condition is false.
// No condition => nothing.
func condFalseRange(inst instruction) interval.Range {
	switch inst.condOp {
	case "":
		return interval.Empty
	case lt:
		return interval.Range{Lo: inst.condRight, Hi: wide}
	case gt:
		return interval.Range{Lo: -wide, Hi: inst.condRight}
	}
	panic("unknown condition operator: " + string(inst.condOp))
}

// invert maps a range of post-instruction values to the range of
// pre-instruction values, assuming the instruction ran.
func invert(r interval.Range, inst instruction) interval.Range {
	switch inst.op {
	case add:
		return r.Shift(-inst.opRight)
	case sub:
		return r.Reflect(inst.opLeft)
	}
	panic("unknown operator: " + string(inst.op))
}

// predecessorRanges returns every range of acc values that could precede inst,
// given post-instruction range r. Empty results are dropped.
func predecessorRanges(inst instruction, r interval.Range) []interval.Range {
	res := make([]interval.Range, 0, 2)

	// The instruction ran.
	if ran := interval.Intersect(invert(r, inst), condTrueRange(inst)); ran.IsValid() {
		res = append(res, ran)
	}

	// The instruction was skipped.
	if skipped := interval.Intersect(r, condFalseRange(inst)); skipped.IsValid() {
		res = append(res, skipped)
	}
	return res
}

// part2 works backwards from item 2026, tracking the set of acc values that
// could lead to it as a list of disjoint ranges.
func part2() int {
	instructions := readInput()
	current := []interval.Range{{Lo: 2026, Hi: 2026}}
	for i := len(instructions) - 1; i >= 0; i-- {
		var next []interval.Range
		for _, r := range current {
			next = append(next, predecessorRanges(instructions[i], r)...)
		}
		current = interval.Merge(next)
	}
	return interval.TotalLen(current)
}

type computer struct {
	acc     int
	program []instruction
}

func NewComputer(acc int, program []instruction) *computer {
	return &computer{
		acc:     acc,
		program: program,
	}
}

func (c *computer) run() int {
	for _, inst := range c.program {
		c.executeInst(inst)
	}
	return c.acc
}

func (c *computer) executeInst(inst instruction) {
	if inst.condOp != "" {
		var left, right int
		if inst.condLeftIsAcc {
			left = c.acc
		} else {
			left = inst.condLeft
		}
		if inst.condRightIsAcc {
			right = c.acc
		} else {
			right = inst.condRight
		}
		var res bool
		if inst.condOp == gt {
			res = left > right
		} else if inst.condOp == lt {
			res = left < right
		} else {
			panic("This wasn't supposed to happen")
		}
		if !res {
			return
		}
	}

	var left, right int
	if inst.leftIsAcc {
		left = c.acc
	} else {
		left = inst.opLeft
	}
	if inst.rightIsAcc {
		right = c.acc
	} else {
		right = inst.opRight
	}
	var val int
	if inst.op == add {
		val = left + right
	} else if inst.op == sub {
		val = left - right
	} else {
		panic("This wasn't supposed to happen")
	}
	c.acc = val
}

// readInput parses each line into an instruction.
func readInput() []instruction {
	return input.Parse("input.txt", parseInstruction)
}

// parseOperand returns the numeric value, or isAcc=true if the token is "acc".
func parseOperand(tok string) (isAcc bool, val int) {
	if tok == "acc" {
		return true, 0
	}
	n, err := strconv.Atoi(tok)
	if err != nil {
		panic(err)
	}
	return false, n
}

// parseInstruction parses lines like "acc = 5 - acc if acc > 10".
// The "if ..." condition is optional; condOp is empty when absent.
func parseInstruction(line string) instruction {
	f := strings.Fields(line)
	if len(f) != 5 && len(f) != 9 {
		panic("bad instruction: " + line)
	}
	var in instruction
	in.leftIsAcc, in.opLeft = parseOperand(f[2])
	in.op = opperator(f[3])
	in.rightIsAcc, in.opRight = parseOperand(f[4])
	if len(f) == 9 {
		in.condLeftIsAcc, in.condLeft = parseOperand(f[6])
		in.condOp = opperator(f[7])
		in.condRightIsAcc, in.condRight = parseOperand(f[8])
	}
	return in
}

const (
	add opperator = "+"
	sub opperator = "-"
	gt  opperator = ">"
	lt  opperator = "<"
)

type opperator string

type instruction struct {
	leftIsAcc  bool
	opLeft     int
	rightIsAcc bool
	opRight    int
	op         opperator

	condLeftIsAcc  bool
	condLeft       int
	condRightIsAcc bool
	condRight      int
	condOp         opperator
}
