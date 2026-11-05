package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Part 1:", part1())
	fmt.Println("Part 2:", part2())
}

type room struct {
	name     string
	sectorID int
	checksum string
}

func part1() int {
	sum := 0
	for _, r := range readInput() {
		if isReal(r) {
			sum += r.sectorID
		}
	}
	return sum
}

func part2() int {
	for _, r := range readInput() {
		if isReal(r) && strings.Contains(decrypt(r), "northpole") {
			return r.sectorID
		}
	}
	panic("room not found")
}

// decrypt rotates each letter forward by the sector ID; dashes become spaces.
func decrypt(r room) string {
	shift := r.sectorID % 26
	out := make([]byte, len(r.name))
	for i := 0; i < len(r.name); i++ {
		c := r.name[i]
		if c == '-' {
			out[i] = ' '
		} else {
			out[i] = byte('a' + (int(c-'a')+shift)%26)
		}
	}
	return string(out)
}

// isReal checks that the checksum is the five most common letters in the
// name, with ties broken alphabetically.
func isReal(r room) bool {
	counts := make(map[rune]int)
	for _, c := range r.name {
		if c != '-' {
			counts[c]++
		}
	}
	letters := make([]rune, 0, len(counts))
	for c := range counts {
		letters = append(letters, c)
	}
	sort.Slice(letters, func(i, j int) bool {
		if counts[letters[i]] != counts[letters[j]] {
			return counts[letters[i]] > counts[letters[j]]
		}
		return letters[i] < letters[j]
	})
	if len(letters) > 5 {
		letters = letters[:5]
	}
	return string(letters) == r.checksum
}

func readInput() []room {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	var rooms []room
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		str := scanner.Text()
		if str == "" {
			continue
		}
		// e.g. aaaaa-bbb-z-y-x-123[abxyz]
		bracket := strings.Index(str, "[")
		lastDash := strings.LastIndex(str, "-")
		id, err := strconv.Atoi(str[lastDash+1 : bracket])
		if err != nil {
			panic(err)
		}
		rooms = append(rooms, room{
			name:     str[:lastDash],
			sectorID: id,
			checksum: str[bracket+1 : len(str)-1],
		})
	}
	return rooms
}
