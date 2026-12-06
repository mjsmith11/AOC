package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/mjsmith11/AOC/lib/graph"
	"github.com/mjsmith11/AOC/lib/input"
)

func main() {
	fmt.Println("Part 1:", part1())
	fmt.Println("Part 2:", part2())
}

func part1() int {
	inp := readInput()
	g := graph.New[int]()

	for _, v := range inp {
		for _, a := range v.adjacent {
			g.AddUndirectedEdge(v.num, a)
		}
	}

	corners := g.NodesWithNEdges(2)
	if len(corners) != 4 {
		panic("Unexpected corner count")
	}

	dist0 := g.HopsFrom(corners[0])
	dist1 := g.HopsFrom(corners[1])
	dist2 := g.HopsFrom(corners[2])
	dist3 := g.HopsFrom(corners[3])

	for k, v := range dist0 {
		if dist1[k] == v && dist2[k] == v && dist3[k] == v {
			return k
		}
	}

	return -1
}

/*
Method

Pick two corners that are adjacent (a side apart), not diagonal. Call them UL and UR. Their distance in edges is s = n-1, where n is the number of nodes per side. If the distance is 2s, you picked diagonal corners, so choose again.
Run a BFS from UL and another from UR. This gives dL and dR for every node.
For a node at column x and row y (with y counted down from the top row), dL = x + y and dR = (s - x) + y. Solving those two equations gives:
x = (dL - dR + s) / 2
y = (dL + dR - s) / 2
*/
func part2() string {
	inp := readInput()
	g := graph.New[int]()

	for _, v := range inp {
		for _, a := range v.adjacent {
			g.AddUndirectedEdge(v.num, a)
		}
	}

	corners := g.NodesWithNEdges(2)
	if len(corners) != 4 {
		panic("Unexpected corner count")
	}
	dist := make([]map[int]int, 4)
	dist[0] = g.HopsFrom(corners[0])
	dist[1] = g.HopsFrom(corners[1])
	dist[2] = g.HopsFrom(corners[2])
	dist[3] = g.HopsFrom(corners[3])

	// find side length of of grid.  It's the distance
	// between two corners, but we have to be sure we don't
	// pick a diagonal because that would be 2s
	s := math.MaxInt
	for i := 1; i < 4; i++ {
		d := dist[0][corners[i]]
		if d < s {
			s = d
		}
	}
	for i, _ := range corners {
		for j, uR := range corners {
			if dist[i][uR] != s {
				continue
			}
			// find x,y for points 1,2,3
			x1 := (dist[i][1] - dist[j][1] + s) / 2
			y1 := (dist[i][1] + dist[j][1] - s) / 2

			x2 := (dist[i][2] - dist[j][2] + s) / 2
			y2 := (dist[i][2] + dist[j][2] - s) / 2

			x3 := (dist[i][3] - dist[j][3] + s) / 2
			y3 := (dist[i][3] + dist[j][3] - s) / 2

			if ans, good := solveReal(dist, i, j, s, x1, y1, x2, y2, x3, y3); good {
				return ans
			}
		}
	}
	return "Didn't find it"
}

func solveReal(dist []map[int]int, i, j, s, x1, y1, x2, y2, x3, y3 int) (string, bool) {
	// if this is the right orientation, the points will be offset like thsi
	if (x1-x2 == 18) && (y1-y2 == -29) && (x1-x3 == -9) && (y1-y3 == -5) {
		// locate 2026
		x2026 := (dist[i][2026] - dist[j][2026] + s) / 2
		y2026 := (dist[i][2026] + dist[j][2026] - s) / 2

		//move x1 to 47,30
		x2026 += (47 - x1)
		y2026 += (30 - y1)
		return fmt.Sprint(x2026, ",", y2026), true
	}
	return "", false
}

func solveExample(dist []map[int]int, i, j, s, x1, y1, x2, y2, x3, y3 int) (string, bool) {
	// if this is the right orientation, the points will be offset like thsi
	if (x1-x2 == 1) && (y1-y2 == -2) && (x1-x3 == -1) && (y1-y3 == 0) {
		// locate 7
		x7 := (dist[i][7] - dist[j][7] + s) / 2
		y7 := (dist[i][7] + dist[j][7] - s) / 2

		//move x1 to 11,20
		x7 += (11 - x1)
		y7 += (20 - y1)
		return fmt.Sprint(x7, ",", y7), true
	}
	return "", false
}

type node struct {
	num      int
	adjacent []int
}

func readInput() []node {
	return input.Parse("input.txt", func(line string) node {
		parts := strings.Split(line, "-")
		nodeId, err := strconv.ParseInt(parts[0], 10, 32)
		if err != nil {
			panic(err)
		}
		n := node{
			num:      int(nodeId),
			adjacent: make([]int, 0),
		}
		adjacentSS := strings.Split(parts[1], ",")
		for _, v := range adjacentSS {
			vI, err := strconv.ParseInt(v, 10, 32)
			if err != nil {
				panic(err)
			}
			n.adjacent = append(n.adjacent, int(vI))
		}

		return n
	})
}
