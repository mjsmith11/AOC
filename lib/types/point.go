package types

import "fmt"

type Point2D struct {
	X int
	Y int
}

func NewPoint2D(x, y int) *Point2D {
	return &Point2D{
		X: x,
		Y: y,
	}
}

// String implements fmt.Stringer.
func (p Point2D) String() string {
	return fmt.Sprintf("(%d,%d)", p.X, p.Y)
}
