// Package graph holds graph utilities shared across solutions.
package graph

import (
	"maps"
	"slices"
)

type Graph[N comparable] struct {
	adj map[N][]N
}

func New[N comparable]() *Graph[N] {
	return &Graph[N]{adj: make(map[N][]N)}
}

func (g *Graph[N]) AddUndirectedEdge(A, B N) {
	g.adj[A] = append(g.adj[A], B)
	g.adj[B] = append(g.adj[B], A)
}

func (g *Graph[N]) Neighbors(n N) []N {
	return g.adj[n]
}

func (g *Graph[N]) Nodes() []N {
	return slices.Collect(maps.Keys(g.adj))
}

// given a starting node, returns a map keyed by nodes
// values as the number of hops required to reach that node
// from the starting node
func (g *Graph[N]) HopsFrom(start N) map[N]int {
	q := make([]N, 0)
	q = append(q, start)
	result := make(map[N]int)
	result[start] = 0
	for len(q) > 0 {
		cur := q[0]
		q = q[1:]
		for _, v := range g.adj[cur] {
			if _, ok := result[v]; !ok {
				result[v] = result[cur] + 1
				q = append(q, v)
			}
		}
	}
	return result
}

func (g *Graph[N]) NodesWithNEdges(num int) []N {
	result := make([]N, 0)
	for k, v := range g.adj {
		if len(v) == num {
			result = append(result, k)
		}
	}
	return result
}
