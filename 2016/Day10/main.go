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

type target struct {
	kind string // "bot" or "output"
	id   int
}

type bot struct {
	chips     []int
	low, high target
}

func part1() int {
	_, _, who := simulate(readInput(), 17, 61)
	return who
}

func part2() int {
	_, outputs, _ := simulate(readInput(), 17, 61)
	return outputs[0][0] * outputs[1][0] * outputs[2][0]
}

// simulate runs the factory until no bot has two chips. It returns the bots,
// the contents of the output bins, and the bot that compared the two given
// chip values (-1 if none did).
func simulate(instructions []string, a, b int) (map[int]*bot, map[int][]int, int) {
	bots := make(map[int]*bot)
	outputs := make(map[int][]int)
	getBot := func(id int) *bot {
		if bots[id] == nil {
			bots[id] = &bot{}
		}
		return bots[id]
	}

	for _, ins := range instructions {
		if strings.HasPrefix(ins, "value") {
			var value, id int
			fmt.Sscanf(ins, "value %d goes to bot %d", &value, &id)
			getBot(id).chips = append(getBot(id).chips, value)
		} else {
			var id, lowID, highID int
			var lowKind, highKind string
			fmt.Sscanf(ins, "bot %d gives low to %s %d and high to %s %d", &id, &lowKind, &lowID, &highKind, &highID)
			bt := getBot(id)
			bt.low = target{lowKind, lowID}
			bt.high = target{highKind, highID}
		}
	}

	give := func(t target, chip int) {
		if t.kind == "bot" {
			getBot(t.id).chips = append(getBot(t.id).chips, chip)
		} else {
			outputs[t.id] = append(outputs[t.id], chip)
		}
	}

	who := -1
	for progress := true; progress; {
		progress = false
		for id, bt := range bots {
			if len(bt.chips) < 2 {
				continue
			}
			lo, hi := bt.chips[0], bt.chips[1]
			if lo > hi {
				lo, hi = hi, lo
			}
			if lo == a && hi == b || lo == b && hi == a {
				who = id
			}
			bt.chips = nil
			give(bt.low, lo)
			give(bt.high, hi)
			progress = true
		}
	}
	return bots, outputs, who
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
