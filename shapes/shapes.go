package shapes

import (
	"fmt"
	"math"
)

// Shape defines a geometric shape that can compute its area and perimeter.
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Rectangle represents a rectangle with width and height.
type Rectangle struct {
	Width  float64
	Height float64
}

// Area returns the area of the rectangle.
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// Perimeter returns the perimeter of the rectangle.
func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// Circle represents a circle with a radius.
type Circle struct {
	Radius float64
}

// Area returns the area of the circle.
func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

// Perimeter returns the circumference of the circle.
func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

// Square represents a square with equal side lengths.
type Square struct {
	Side float64
}

// Area returns the area of the square.
func (s Square) Area() float64 {
	return s.Side * s.Side
}

// Perimeter returns the perimeter of the square.
func (s Square) Perimeter() float64 {
	return 4 * s.Side
}

// Triangle represents a triangle defined by three side lengths.
type Triangle struct {
	SideA float64
	SideB float64
	SideC float64
}

// Area returns the area of the triangle using Heron's formula.
func (t Triangle) Area() float64 {
	s := t.Perimeter() / 2
	radicand := s * (s - t.SideA) * (s - t.SideB) * (s - t.SideC)
	if radicand <= 0 {
		return 0
	}
	return math.Sqrt(radicand)
}

// Perimeter returns the perimeter of the triangle.
func (t Triangle) Perimeter() float64 {
	return t.SideA + t.SideB + t.SideC
}

func shapeName(s Shape) string {
	switch s.(type) {
	case Rectangle:
		return "Rectangle"
	case Circle:
		return "Circle"
	case Square:
		return "Square"
	case Triangle:
		return "Triangle"
	default:
		return fmt.Sprintf("%T", s)
	}
}

// PrintShapes creates a slice of shapes and prints each shape's type, area, and perimeter.
func PrintShapes() {
	list := []Shape{
		Rectangle{Width: 3, Height: 4},
		Circle{Radius: 1},
		Square{Side: 2},
		Triangle{SideA: 3, SideB: 4, SideC: 5},
	}

	fmt.Println("\n=== Shapes ===")
	for _, s := range list {
		fmt.Printf("%-9s area: %.2f perimeter: %.2f\n", shapeName(s), s.Area(), s.Perimeter())
	}
}
