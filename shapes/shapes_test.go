package shapes

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-6
}

func TestShapesAreaAndPerimeter(t *testing.T) {
	rect := Rectangle{Width: 3, Height: 4}
	if !almostEqual(rect.Area(), 12.0) || !almostEqual(rect.Perimeter(), 14.0) {
		t.Fatalf("unexpected rectangle metrics: area=%.2f perimeter=%.2f", rect.Area(), rect.Perimeter())
	}

	circle := Circle{Radius: 1}
	if !almostEqual(circle.Area(), math.Pi) || !almostEqual(circle.Perimeter(), 2*math.Pi) {
		t.Fatalf("unexpected circle metrics: area=%.2f perimeter=%.2f", circle.Area(), circle.Perimeter())
	}

	square := Square{Side: 2}
	if !almostEqual(square.Area(), 4.0) || !almostEqual(square.Perimeter(), 8.0) {
		t.Fatalf("unexpected square metrics: area=%.2f perimeter=%.2f", square.Area(), square.Perimeter())
	}

	triangle := Triangle{SideA: 3, SideB: 4, SideC: 5}
	if !almostEqual(triangle.Area(), 6.0) || !almostEqual(triangle.Perimeter(), 12.0) {
		t.Fatalf("unexpected triangle metrics: area=%.2f perimeter=%.2f", triangle.Area(), triangle.Perimeter())
	}

	// Degenerate triangle should not return NaN
	invalid := Triangle{SideA: 1, SideB: 2, SideC: 10}
	if invalid.Area() != 0 {
		t.Fatalf("expected 0 area for invalid triangle, got %v", invalid.Area())
	}

	// Verify all types satisfy Shape
	_ = []Shape{rect, circle, square, triangle}
}
