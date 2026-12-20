package shapes

import (
	"fmt"
	"math"
	"strings"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64      { return r.Width * r.Height }
func (r Rectangle) Perimeter() float64 { return 2 * (r.Width + r.Height) }

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64      { return math.Pi * c.Radius * c.Radius }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.Radius }

type Square struct {
	Side float64
}

func (s Square) Area() float64      { return s.Side * s.Side }
func (s Square) Perimeter() float64 { return 4 * s.Side }

type Triangle struct {
	SideA, SideB, SideC float64
}

func (t Triangle) Area() float64 {
	p := t.Perimeter() / 2
	return math.Sqrt(p * (p - t.SideA) * (p - t.SideB) * (p - t.SideC))
}

func (t Triangle) Perimeter() float64 { return t.SideA + t.SideB + t.SideC }

func typeName(s Shape) string {
	return strings.TrimPrefix(fmt.Sprintf("%T", s), "shapes.")
}

func Run() {
	fmt.Println("=== Shapes ===")
	list := []Shape{
		Rectangle{Width: 4, Height: 3},
		Circle{Radius: 1},
		Square{Side: 2},
		Triangle{SideA: 3, SideB: 4, SideC: 5},
	}
	for _, s := range list {
		fmt.Printf("%s area: %.2f perimeter: %.2f\n", typeName(s), s.Area(), s.Perimeter())
	}
}
