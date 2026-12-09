package main

import (
	"fmt"

	"github.com/mjsmith11/AOC/lib/input"
	"github.com/mjsmith11/AOC/lib/types"
)

func main() {
	moves := input.Read("input.txt")
	fmt.Println("Part 1:", housesVisited(moves, 1))
	fmt.Println("Part 2:", housesVisited(moves, 2))
}

// housesVisited counts the distinct houses that get a present when the given
// number of deliverers (Santa, then Robo-Santa, ...) take turns following moves.
func housesVisited(moves string, deliverers int) int {
	// everyone starts at the origin, which already gets a present
	positions := make([]types.Point2D, deliverers)
	visited := map[types.Point2D]bool{{}: true}

	for i, m := range moves {
		who := i % deliverers
		p := positions[who]
		switch m {
		case '^':
			p.Y--
		case 'v':
			p.Y++
		case '>':
			p.X++
		case '<':
			p.X--
		}
		positions[who] = p
		visited[p] = true
	}
	return len(visited)
}
