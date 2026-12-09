package main

import "testing"

func parse(lines ...string) []step {
	steps := make([]step, len(lines))
	for i, l := range lines {
		steps[i] = parseStep(l)
	}
	return steps
}

func TestPart1(t *testing.T) {
	cases := []struct {
		steps []string
		want  int
	}{
		{[]string{"turn on 0,0 through 999,999"}, 1000000},
		{[]string{"toggle 0,0 through 999,0"}, 1000},
		{[]string{"turn on 0,0 through 999,999", "turn off 499,499 through 500,500"}, 999996},
		// overlap of 4 lights goes off, the other 5 toggled lights come on
		{[]string{"turn on 0,0 through 2,2", "toggle 1,1 through 3,3"}, 9 - 4 + 5},
	}
	for _, c := range cases {
		if got := run(parse(c.steps...), rulesPart1); got != c.want {
			t.Errorf("part 1 %v = %d, want %d", c.steps, got, c.want)
		}
	}
}

func TestPart2(t *testing.T) {
	cases := []struct {
		steps []string
		want  int
	}{
		{[]string{"turn on 0,0 through 0,0"}, 1},
		{[]string{"toggle 0,0 through 999,999"}, 2000000},
		{[]string{"turn off 0,0 through 0,0"}, 0}, // brightness never drops below 0
	}
	for _, c := range cases {
		if got := run(parse(c.steps...), rulesPart2); got != c.want {
			t.Errorf("part 2 %v = %d, want %d", c.steps, got, c.want)
		}
	}
}
