package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println("Part 1:", part1())
	fmt.Println("Part 2:", part2())
}

func part1() int {
	sum := 0
	for _, v := range readInput() {
		sum += determineMinInstructions(v)
	}
	return sum
}

func part2() int {
	var sb strings.Builder
	for _, v := range readInput() {
		sb.WriteString(v)
	}
	return determineMinInstructions(sb.String())
}

func determineMinInstructions(code string) int {
	for i := 1; i <= len(code); i++ {
		if checkIsPossible(code, i) {
			return i
		}
	}
	return -1
}

func checkIsPossible(code string, insLen int) bool {
	for start := 0; start < insLen; start++ {
		if !checkChar(code, start, insLen) {
			return false
		}
	}
	return true
}

func checkChar(code string, start, insLen int) bool {
	establishedColor := '0'
	for i := start; i < len(code); i += insLen {
		thisChar := code[i]
		if thisChar == '?' {
			continue
		}
		if establishedColor == '0' {
			establishedColor = rune(thisChar)
			continue
		}
		if thisChar != byte(establishedColor) {
			return false
		}
	}
	return true
}

func readInput() []string {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	a := make([]string, 0)

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		str := scanner.Text()
		a = append(a, str)
	}
	return a
}
