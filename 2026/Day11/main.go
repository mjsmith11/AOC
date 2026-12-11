package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/mjsmith11/AOC/lib/input"
)

func main() {
	fmt.Println("Part 1:", part1())
	fmt.Println("Part 2:", part2())
}

func part1() int {
	c := NewComputer(2026, readInput())
	return c.run()
}

type accRange struct {
	hi int
	lo int
}

func (r *accRange) isValid() bool {
	return r.lo <= r.hi
}

const wide = 1_000_000_000_000_000

// intersect returns the overlap of a and b. The result may be invalid (empty).
func intersect(a, b accRange) accRange {
	lo := max(a.lo, b.lo)
	hi := min(a.hi, b.hi)
	return accRange{
		hi: hi,
		lo: lo,
	}
}

// condTrueRange returns the interval of acc values for which inst's condition holds.
// No condition => everything, i.e. [-wide, wide].
func condTrueRange(inst instruction) accRange {
	if inst.condOp == "" {
		return accRange{lo: -wide, hi: wide}
	}
	if inst.condOp == lt {
		return accRange{
			lo: -1 * wide,
			hi: inst.condRight - 1,
		}
	} else {
		return accRange{
			lo: inst.condRight + 1,
			hi: wide,
		}
	}
}

// condFalseRange returns the interval of acc values for which inst's condition is false.
// No condition => nothing (return an invalid range such as lo: 1, hi: 0).
func condFalseRange(inst instruction) accRange {
	if inst.condOp == "" {
		return accRange{lo: 1, hi: 0}
	}
	if inst.condOp == lt {
		return accRange{
			lo: inst.condRight,
			hi: wide,
		}
	} else {
		return accRange{
			lo: -1 * wide,
			hi: inst.condRight,
		}
	}
}

// invert maps a range of post-instruction values to the range of
// pre-instruction values, assuming the instruction ran.
func (r accRange) invert(inst instruction) accRange {
	if inst.op == add {
		return accRange{
			lo: r.lo - inst.opRight,
			hi: r.hi - inst.opRight,
		}
	} else {
		newLo := inst.opLeft - r.hi
		newHi := inst.opLeft - r.lo
		return accRange{
			lo: newLo,
			hi: newHi,
		}
	}
}

// predecessorRanges: every range of acc values that could precede inst,
// given post-instruction range r. Drop invalid (empty) results.
func predecessorRanges(inst instruction, r accRange) []accRange {
	res := make([]accRange, 0, 2)
	// Case 1: the instruction ran.
	ran := intersect(r.invert(inst), condTrueRange(inst))
	if ran.isValid() {
		res = append(res, ran)
	}

	// Case 2: the instruction was skipped.
	skipped := intersect(r, condFalseRange(inst))
	if skipped.isValid() {
		res = append(res, skipped)
	}
	return res
}

// mergeRanges sorts by lo and folds together overlapping or touching ranges
// (next.lo <= cur.hi+1), returning a minimal disjoint list.
func mergeRanges(rs []accRange) []accRange {
	if len(rs) == 0 {
		return rs
	}
	sort.Slice(rs, func(i, j int) bool { return rs[i].lo < rs[j].lo })
	out := []accRange{rs[0]}
	for _, r := range rs[1:] {
		last := &out[len(out)-1]
		if r.lo <= last.hi+1 {
			last.hi = max(last.hi, r.hi)
		} else {
			out = append(out, r)
		}
	}
	return out
}

func part2() int {
	instructions := readInput()
	current := []accRange{{lo: 2026, hi: 2026}}
	for i := len(instructions) - 1; i >= 0; i-- {
		next := make([]accRange, 0, len(current)*2)
		for _, r := range current {
			next = append(next, predecessorRanges(instructions[i], r)...)
		}
		current = mergeRanges(next)
	}
	total := 0
	for _, r := range current {
		total += r.hi - r.lo + 1
	}
	return total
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
