package main

import "fmt"

const (
	mod = 6
	inp = "ygrvvrygryygggroogvyvygyryvvrygyvorooovggrovvyggyooggyvygrygyryoyygryryrygogrorygyrgygogvrggrogyyvgorggoggrryrrgrgyyrrogyrygryyvyyrygvoroyyrrygryyooyrygyyryoyvgyyrvgvrygggvyoggvgyogrvgyyvvgoygyggvrgvvrryyyggyryvyvovyggroyryyyogrryygygyrgyyvgvggggrvyorrrvyyygoryrgogyyyrryyoyoyvryoyooyrgyoorrggyggyyoggyoggogvyggrgoovyygyrygoygygyvvrgrrvrgrgrvgvyoyygrogovryygoygygvyggggrvyrgrgggyyryryyyyryvygrgrrorgoyyrorvgygggoryyoyrryrggyvoggrrgyyoyggoyyyyorrgoygoogyryrvryvggygrgrrggyyrrgorygrgyyyyvyvrryrogyvgrvvryggvgyogryyvoggvyyryrgorrorryrgrrgvygorrrvyrgyyoyyogyyoggvyvgrgoovrryrrrroyoygyygvvgrvyorrgvgyvyvgyrrrryrgyogyogyoyryvyoyvyryyggorryrrvygyvyyygroygrvggyrrgyvyyrrrgvrrggyyvggvgrorrryorvrgrgyvryoorygoygoyyrvvgryyyryyryggvvvrrvgogyryorogrgrrrrryoygyyyrrgrryyyvvgvrorgyvgyvyogryryyrvgyyrgyovygyvrgryggggyggyyrgggggoyyyygrrgryryyyvryorygyvvgrgrgvgogyygyvyryryyogggryyrrygygyygvgrryvorryoygyooryorrrgoyyyvoyyvgvryygrygvoygvyryyvyygggyvoorgogygyrorvvrrrryryggyyogrvvr"
)

var (
	key = map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
)

func main() {
	fmt.Println("Part 1:", part1())
	fmt.Println("Part 2:", part2())
}

func part1() int {
	current := 'r'
	steps := 0

	for _, r := range inp {
		dist := key[r] - key[current]
		if dist <= 0 {
			dist += mod
		}
		steps += dist
		current = r
	}

	return steps
}

func part2() int {
	counts := make(map[rune]int)
	for _, r := range inp {
		counts[r]++
	}
	current := 'r'
	steps := 0

	for {
		maxDist := 0
		maxInst := '0'
		for k, v := range counts {
			dist := key[k] - key[current]
			if dist <= 0 {
				dist += mod
			}
			if v > 0 && dist > maxDist {
				maxDist = dist
				maxInst = k
			}
		}
		if maxDist == 0 {
			break
		}

		steps += maxDist
		current = maxInst
		counts[maxInst]--
	}
	return steps
}
