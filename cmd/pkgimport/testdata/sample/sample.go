// Package sample is the input of the pkgimport golden test.
package sample

// Version is the version of the sample package.
const Version = "v1.0.0"

// ErrNotFound is returned when nothing is found.
var ErrNotFound = notFound{}

var unexported = 1

// Point is a point in a plane.
type Point struct {
	X, Y int
}

// Shape is anything with an area.
type Shape interface {
	Area() float64
}

// NewPoint returns a new Point.
func NewPoint(x, y int) Point {
	return Point{X: x, Y: y}
}

// Distance returns the Manhattan distance between two points.
func Distance(a, b Point) int {
	return abs(a.X-b.X) + abs(a.Y-b.Y)
}

type notFound struct{}

func (notFound) Error() string { return "not found" }

func abs(i int) int {
	if i < 0 {
		return -i
	}
	return i + unexported - 1
}
