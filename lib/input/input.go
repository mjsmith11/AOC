package input

import (
	"os"
	"strings"
)

// Read returns the whole file without trailing newlines.
func Read(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	s := strings.ReplaceAll(string(b), "\r\n", "\n")
	return strings.TrimRight(s, "\n")
}

func Lines(path string) []string {
	return strings.Split(Read(path), "\n")
}

// Parse applies f to every line.
func Parse[T any](path string, f func(string) T) []T {
	var out []T
	for _, line := range Lines(path) {
		out = append(out, f(line))
	}
	return out
}
