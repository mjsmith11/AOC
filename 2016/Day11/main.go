package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
)

func main() {
	fmt.Println("Part 1:", part1())
	fmt.Println("Part 2:", part2())
}

func part1() int {
	return minSteps(readInput())
}

func part2() int {
	start := readInput()
	// elerium and dilithium generators and chips start on the first floor
	start.pairs = append(start.pairs, pair{0, 0}, pair{0, 0})
	return minSteps(start)
}

// pair holds the floors (0-3) of one element's generator and microchip.
type pair struct{ gen, chip int }

type state struct {
	elevator int
	pairs    []pair
}

// key canonicalizes a state. Elements are interchangeable, so only the
// multiset of (generator, chip) floors matters.
func (s state) key() string {
	ps := make([]pair, len(s.pairs))
	copy(ps, s.pairs)
	sort.Slice(ps, func(i, j int) bool {
		if ps[i].gen != ps[j].gen {
			return ps[i].gen < ps[j].gen
		}
		return ps[i].chip < ps[j].chip
	})
	return fmt.Sprint(s.elevator, ps)
}

// safe reports whether no chip is left on a floor with a foreign generator
// without its own generator.
func (s state) safe() bool {
	for _, p := range s.pairs {
		if p.chip == p.gen {
			continue
		}
		for _, q := range s.pairs {
			if q.gen == p.chip {
				return false
			}
		}
	}
	return true
}

func (s state) done() bool {
	for _, p := range s.pairs {
		if p.gen != 3 || p.chip != 3 {
			return false
		}
	}
	return true
}

// minSteps does a breadth-first search for the fewest elevator moves.
func minSteps(start state) int {
	seen := map[string]bool{start.key(): true}
	frontier := []state{start}
	for steps := 0; len(frontier) > 0; steps++ {
		var next []state
		for _, s := range frontier {
			if s.done() {
				return steps
			}
			for _, n := range s.moves() {
				if k := n.key(); !seen[k] && n.safe() {
					seen[k] = true
					next = append(next, n)
				}
			}
		}
		frontier = next
	}
	return -1
}

// moves lists the states reachable by taking one or two items up or down.
func (s state) moves() []state {
	// items are numbered 2*i for generator i and 2*i+1 for its chip
	var here []int
	for i, p := range s.pairs {
		if p.gen == s.elevator {
			here = append(here, 2*i)
		}
		if p.chip == s.elevator {
			here = append(here, 2*i+1)
		}
	}

	var res []state
	for _, dir := range []int{-1, 1} {
		to := s.elevator + dir
		if to < 0 || to > 3 {
			continue
		}
		for a := 0; a < len(here); a++ {
			for b := a; b < len(here); b++ {
				n := state{elevator: to, pairs: make([]pair, len(s.pairs))}
				copy(n.pairs, s.pairs)
				for _, item := range []int{here[a], here[b]} {
					if item%2 == 0 {
						n.pairs[item/2].gen = to
					} else {
						n.pairs[item/2].chip = to
					}
				}
				res = append(res, n)
			}
		}
	}
	return res
}

var (
	genRe  = regexp.MustCompile(`(\w+) generator`)
	chipRe = regexp.MustCompile(`(\w+)-compatible microchip`)
)

func readInput() state {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	index := make(map[string]int)
	var pairs []pair
	get := func(name string) int {
		if i, ok := index[name]; ok {
			return i
		}
		index[name] = len(pairs)
		pairs = append(pairs, pair{})
		return index[name]
	}

	floor := 0
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}
		for _, m := range genRe.FindAllStringSubmatch(line, -1) {
			pairs[get(m[1])].gen = floor
		}
		for _, m := range chipRe.FindAllStringSubmatch(line, -1) {
			pairs[get(m[1])].chip = floor
		}
		floor++
	}
	return state{elevator: 0, pairs: pairs}
}
