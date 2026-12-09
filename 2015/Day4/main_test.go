package main

import "testing"

func TestLowestNumber(t *testing.T) {
	cases := []struct {
		key    string
		zeroes int
		want   int
	}{
		{"abcdef", 5, 609043},
		{"pqrstuv", 5, 1048970},
	}
	for _, c := range cases {
		if got := lowestNumber(c.key, c.zeroes); got != c.want {
			t.Errorf("lowestNumber(%q, %d) = %d, want %d", c.key, c.zeroes, got, c.want)
		}
	}
}
