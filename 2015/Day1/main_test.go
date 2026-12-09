package main

import "testing"

func TestFinalFloor(t *testing.T) {
	cases := map[string]int{
		"(())": 0, "()()": 0, "(((": 3, "(()(()(": 3, "))(((((": 3,
		"())": -1, "))(": -1, ")))": -3, ")())())": -3,
	}
	for in, want := range cases {
		if got := finalFloor(in); got != want {
			t.Errorf("finalFloor(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestFirstBasementPosition(t *testing.T) {
	cases := map[string]int{")": 1, "()())": 5, "(((": 0}
	for in, want := range cases {
		if got := firstBasementPosition(in); got != want {
			t.Errorf("firstBasementPosition(%q) = %d, want %d", in, got, want)
		}
	}
}
