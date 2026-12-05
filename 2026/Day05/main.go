package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Part 1:", part1())
	fmt.Println("Part 2:", part2())
}

func part2() int64 {
	inp := getInput()
	q := make([]string, 0)
	q = append(q, "0")

	seen := make(map[string]bool)

	for len(q) > 0 {
		state := q[0]
		q = q[1:]

		for _, f := range inp {
			end := f(state)
			if len(end) <= 4 {
				if _, ok := seen[end]; !ok {
					seen[end] = true
					q = append(q, end)
				}
			}
		}
	}
	var sum int64 = 0
	for k, _ := range seen {
		v, _ := strconv.ParseInt(k, 10, 64)
		sum += v
	}
	return sum
}

func part1() int64 {
	inp := getInput()

	seen := make(map[string]bool)

	// no press
	seen["0"] = true

	// 1st press
	for _, f := range inp {
		start := "0"
		end1 := f(start)
		seen[end1] = true

		// 2nd press
		for _, f2 := range inp {
			end2 := f2(end1)
			seen[end2] = true

			// 3rd press
			for _, f3 := range inp {
				end3 := f3(end2)
				seen[end3] = true
			}
		}
	}
	var sum int64 = 0
	for k, _ := range seen {
		v, _ := strconv.ParseInt(k, 10, 64)
		sum += v
	}
	return sum
}
func getAppend(num string) func(string) string {
	return func(inp string) string {
		if inp == "0" {
			return num
		}
		return inp + num
	}
}

func getMult(a int64) func(string) string {
	return func(inp string) string {
		inpI, _ := strconv.ParseInt(inp, 10, 64)
		return fmt.Sprint(a * inpI)
	}
}

func getDiv(a int64) func(string) string {
	return func(inp string) string {
		inpI, _ := strconv.ParseInt(inp, 10, 64)
		return fmt.Sprint(inpI / a)
	}
}

func getSwap(a, b rune) func(string) string {
	return func(inp string) string {
		var sb strings.Builder
		for _, r := range inp {
			if r == a {
				sb.WriteRune(b)
			} else {
				sb.WriteRune(r)
			}
		}
		return sb.String()
	}
}

func octal(inp string) string {
	inpI, _ := strconv.ParseInt(inp, 10, 64)
	nums := make([]int64, 0)
	q := inpI
	for q > 0 {
		r := q % 8
		q = q / 8
		nums = append(nums, r)
	}
	var sb strings.Builder
	for i := len(nums) - 1; i >= 0; i-- {
		sb.WriteString(fmt.Sprint(nums[i]))
	}
	return sb.String()
}

func backspace(inp string) string {
	if len(inp) <= 1 {
		return "0"
	}
	return inp[:len(inp)-1]
}

func getInput() []func(string) string {
	// //[9] [*9] [/2] [1->9] [oct] [bksp]
	// return []func(string) string{
	// 	getAppend("9"),
	// 	getMult(9),
	// 	getDiv(2),
	// 	getSwap('1', '9'),
	// 	octal,
	// 	backspace,
	// }
	// [*6] [1->9] [9] [3] [0->4] [oct] [bksp] [/3] [*5]
	return []func(string) string{
		getMult(6),
		getSwap('1', '9'),
		getAppend("9"),
		getAppend("3"),
		getSwap('0', '4'),
		octal,
		backspace,
		getDiv(3),
		getMult(5),
	}
}
