package main

import "testing"

func TestIsNice1(t *testing.T) {
	cases := map[string]bool{
		"ugknbfddgicrmopn": true,
		"aaa":              true,
		"jchzalrnumimnmhp": false,
		"haegwjzuvuyypxyu": false,
		"dvszwmarrgswjxmb": false,
	}
	for in, want := range cases {
		if got := isNice1(in); got != want {
			t.Errorf("isNice1(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestIsNice2(t *testing.T) {
	cases := map[string]bool{
		"qjhvhtzxzqqjkmpb": true,
		"xxyxx":            true,
		"uurcxstgmygtbstg": false,
		"ieodomkazucvgmuy": false,
		"aaa":              false, // pair overlaps itself
		"aaaa":             true,
	}
	for in, want := range cases {
		if got := isNice2(in); got != want {
			t.Errorf("isNice2(%q) = %v, want %v", in, got, want)
		}
	}
}
