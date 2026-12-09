package main

import "testing"

func TestBox(t *testing.T) {
	cases := []struct {
		in     string
		paper  int
		ribbon int
	}{
		{"2x3x4", 58, 34},
		{"1x1x10", 43, 14},
		{"4x3x2", 58, 34}, // order of dimensions does not matter
	}
	for _, c := range cases {
		b := parseBox(c.in)
		if got := b.paper(); got != c.paper {
			t.Errorf("%s paper = %d, want %d", c.in, got, c.paper)
		}
		if got := b.ribbon(); got != c.ribbon {
			t.Errorf("%s ribbon = %d, want %d", c.in, got, c.ribbon)
		}
	}
}
