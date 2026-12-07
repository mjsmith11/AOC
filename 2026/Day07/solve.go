package main

// Part 2 uses Gaussian elimination. Each point's coordinate is an unknown, and
// each input line is an equation linking them. For the x axis:
//
//	A is at 5,9           1*A = 5
//	A is +3,-1 from B     1*A - 1*B = 3
//	M is between A and B  2*M - 1*A - 1*B = 0
//
// We take one equation at a time, rearrange it to define one unknown in terms
// of others, and replace that unknown everywhere else. For example:
//
//	P is between Q and R, where P is at 10    -Q - R = -20
//	Q is +4 from R                             Q - R = 4
//
// The first gives Q = 20 - R. Putting that into the second gives
// 20 - 2R = 4, so R = 8, and therefore Q = 12.

import (
	"math"

	"github.com/mjsmith11/AOC/lib/types"
)

// Coefficients smaller than this are float noise.
const epsilon = 1e-9

// axis picks which coordinate of a point we are currently solving for.
type axis func(types.Point2D) int

func xAxis(p types.Point2D) int { return p.X }
func yAxis(p types.Point2D) int { return p.Y }

// equation means: sum of terms[v]*v == constant
//
// terms maps a point name to its coefficient. For example 1*A - 1*B = 3 is
// terms {"A": 1, "B": -1} and constant 3.
type equation struct {
	terms    map[string]float64
	constant float64
}

// add accumulates, because a line may name the same point twice.
func (e *equation) add(name string, coefficient float64) {
	e.terms[name] += coefficient
}

func newEquation(constant int) equation {
	return equation{terms: map[string]float64{}, constant: float64(constant)}
}

// Equation for "name is at location": name = location
func (a *absolute) Equation(name string, ax axis) equation {
	e := newEquation(ax(a.location))
	e.add(name, 1)
	return e
}

// Equation for "name is +d from waypoint": name - waypoint = d
func (r *relative) Equation(name string, ax axis) equation {
	e := newEquation(ax(*types.NewPoint2D(r.dX, r.dY)))
	e.add(name, 1)
	e.add(r.waypointName, -1)
	return e
}

// Equation for "name is between A and B". name = (A + B) / 2, rearranged to
// 2*name - A - B = 0
func (m *midpoint) Equation(name string, ax axis) equation {
	e := newEquation(0)
	e.add(name, 2)
	e.add(m.endpointAName, -1)
	e.add(m.endpointBName, -1)
	return e
}

// substitute removes v from target. source must have a coefficient of 1 for v.
//
// It subtracts factor copies of source from target, where factor is v's
// coefficient in target, so v cancels out. With v = Q:
//
//	target:  1*Q - 1*R = 4      (factor is 1)
//	source:  1*Q + 1*R = 20
//	result:       -2*R = -16
func substitute(target *equation, source equation, v string) {
	factor := target.terms[v] // 0 if v isn't in target
	if factor == 0 {
		return
	}
	for name, coefficient := range source.terms {
		target.add(name, -factor*coefficient)
		if math.Abs(target.terms[name]) < epsilon {
			delete(target.terms, name)
		}
	}
	target.constant -= factor * source.constant
}

// solve returns the value of want along one axis, if it is determined.
func solve(pts map[string][]resolver, ax axis, want string) (float64, bool) {
	// solved["Q"] is the equation that defines Q. Its coefficient for Q is 1,
	// and Q appears in no other equation in the map.
	solved := map[string]equation{}

	for name, defs := range pts {
		for _, def := range defs {
			e := def.Equation(name, ax)

			// e may mention points that already have a definition. Remove every
			// such variable, so e only holds ones we haven't dealt with.
			for v, source := range solved {
				substitute(&e, source, v)
			}

			// Solve for the variable with the largest coefficient, which keeps
			// float error small. None left means the line was redundant.
			pivot, largest := "", epsilon
			for v, coefficient := range e.terms {
				if math.Abs(coefficient) > largest {
					pivot, largest = v, math.Abs(coefficient)
				}
			}
			if pivot == "" {
				continue
			}
			// Divide the whole equation so the pivot's coefficient becomes 1,
			// which makes e the definition of pivot.
			scale := e.terms[pivot]
			for v := range e.terms {
				e.terms[v] /= scale
			}
			e.constant /= scale

			// Earlier definitions may mention pivot. Replace it there too.
			for v, target := range solved {
				substitute(&target, e, pivot)
				solved[v] = target // the constant changed on a copy
			}
			solved[pivot] = e
		}
	}

	// If want's equation has no other terms, it reads 1*want = constant, so the
	// constant is the answer. Other points may stay undetermined, which is fine.
	e, ok := solved[want]
	return e.constant, ok && len(e.terms) == 1
}
