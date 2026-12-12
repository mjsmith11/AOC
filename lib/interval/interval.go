// Package interval provides inclusive integer ranges and set operations on them.
package interval

import "sort"

// Range is the inclusive integer interval [Lo, Hi].
// A Range with Lo > Hi is empty.
type Range struct {
	Lo, Hi int
}

// Empty is a canonical empty range.
var Empty = Range{Lo: 1, Hi: 0}

// IsValid reports whether the range contains at least one integer.
func (r Range) IsValid() bool {
	return r.Lo <= r.Hi
}

// Contains reports whether n lies within the range.
func (r Range) Contains(n int) bool {
	return r.Lo <= n && n <= r.Hi
}

// Len returns the number of integers in the range, or 0 if it is empty.
func (r Range) Len() int {
	if !r.IsValid() {
		return 0
	}
	return r.Hi - r.Lo + 1
}

// Shift returns the range with n added to every value.
func (r Range) Shift(n int) Range {
	return Range{Lo: r.Lo + n, Hi: r.Hi + n}
}

// Reflect returns the range of x - v for every v in r.
func (r Range) Reflect(x int) Range {
	return Range{Lo: x - r.Hi, Hi: x - r.Lo}
}

// Intersect returns the overlap of a and b. The result is empty
// (IsValid is false) if they do not overlap.
func Intersect(a, b Range) Range {
	return Range{Lo: max(a.Lo, b.Lo), Hi: min(a.Hi, b.Hi)}
}

// Merge returns a minimal sorted list of disjoint ranges covering exactly the
// integers covered by rs. Overlapping and adjacent ranges (e.g. [1,5] and
// [6,9]) are combined, and empty ranges are dropped. The input is not modified.
func Merge(rs []Range) []Range {
	valid := make([]Range, 0, len(rs))
	for _, r := range rs {
		if r.IsValid() {
			valid = append(valid, r)
		}
	}
	if len(valid) == 0 {
		return valid
	}
	sort.Slice(valid, func(i, j int) bool { return valid[i].Lo < valid[j].Lo })
	out := []Range{valid[0]}
	for _, r := range valid[1:] {
		last := &out[len(out)-1]
		if r.Lo <= last.Hi+1 {
			last.Hi = max(last.Hi, r.Hi)
		} else {
			out = append(out, r)
		}
	}
	return out
}

// TotalLen returns the number of integers covered by rs, assuming the ranges
// are disjoint (for example, the output of Merge).
func TotalLen(rs []Range) int {
	total := 0
	for _, r := range rs {
		total += r.Len()
	}
	return total
}
