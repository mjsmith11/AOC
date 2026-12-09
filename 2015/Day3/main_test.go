package main

import "testing"

func TestHousesVisited(t *testing.T) {
	cases := []struct {
		moves      string
		deliverers int
		want       int
	}{
		{">", 1, 2},
		{"^>v<", 1, 4},
		{"^v^v^v^v^v", 1, 2},
		{"^v", 2, 3},
		{"^>v<", 2, 3},
		{"^v^v^v^v^v", 2, 11},
	}
	for _, c := range cases {
		if got := housesVisited(c.moves, c.deliverers); got != c.want {
			t.Errorf("housesVisited(%q, %d) = %d, want %d", c.moves, c.deliverers, got, c.want)
		}
	}
}
