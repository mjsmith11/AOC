package main

import (
	"fmt"
	"strings"

	"github.com/mjsmith11/AOC/lib/input"
)

const size = 1000

func main() {
	steps := input.Parse("input.txt", parseStep)
	fmt.Println("Part 1:", run(steps, rulesPart1))
	fmt.Println("Part 2:", run(steps, rulesPart2))
}

type action int

const (
	turnOn action = iota
	turnOff
	toggle
)

// step is one instruction: an action applied to the inclusive rectangle
// from (x1, y1) to (x2, y2).
type step struct {
	action         action
	x1, y1, x2, y2 int
}

// parseStep reads lines like "turn on 0,0 through 999,999".
func parseStep(line string) step {
	var s step
	switch {
	case strings.HasPrefix(line, "turn on "):
		s.action = turnOn
		line = strings.TrimPrefix(line, "turn on ")
	case strings.HasPrefix(line, "turn off "):
		s.action = turnOff
		line = strings.TrimPrefix(line, "turn off ")
	case strings.HasPrefix(line, "toggle "):
		s.action = toggle
		line = strings.TrimPrefix(line, "toggle ")
	default:
		panic("unknown instruction: " + line)
	}
	if _, err := fmt.Sscanf(line, "%d,%d through %d,%d", &s.x1, &s.y1, &s.x2, &s.y2); err != nil {
		panic(err)
	}
	return s
}

// rules says how one light's value changes for each action.
type rules func(a action, v int) int

func rulesPart1(a action, v int) int {
	switch a {
	case turnOn:
		return 1
	case turnOff:
		return 0
	default:
		return 1 - v
	}
}

func rulesPart2(a action, v int) int {
	switch a {
	case turnOn:
		return v + 1
	case turnOff:
		return max(0, v-1)
	default:
		return v + 2
	}
}

// run applies every step using the given rules and returns the sum of all
// light values: the lit count for part 1, the total brightness for part 2.
func run(steps []step, r rules) int {
	lights := make([][]int, size)
	for i := range lights {
		lights[i] = make([]int, size)
	}
	for _, s := range steps {
		for y := s.y1; y <= s.y2; y++ {
			for x := s.x1; x <= s.x2; x++ {
				lights[y][x] = r(s.action, lights[y][x])
			}
		}
	}
	total := 0
	for _, row := range lights {
		for _, v := range row {
			total += v
		}
	}
	return total
}
