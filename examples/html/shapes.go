// Package shapes computes the area of simple shapes.
//
//documentit:html examples/html/docs/index.html "#overview"
package shapes

import "math"

// Circle returns the area of a circle with the given **radius**.
//
// | radius | area  |
// | ------ | ----- |
// | 1      | 3.14  |
// | 2      | 12.57 |
//
//documentit:html examples/html/docs/index.html "#circle"
func Circle(radius float64) float64 {
	return math.Pi * radius * radius
}

// Square returns the area of a square with the given side:
//
//	shapes.Square(3) // 9
//
//documentit:html examples/html/docs/index.html "#square"
func Square(side float64) float64 {
	return side * side
}
