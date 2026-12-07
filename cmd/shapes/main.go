package main

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Named struct {
	Name string
}

type Rect struct {
	Named
	W, H float64
}

type Circle struct {
	Named
	R float64
}

type Triangle struct {
	Named
	A, B, C float64
}

func (r Rect) Area() float64      { return r.W * r.H }
func (r Rect) Perimeter() float64 { return 2 * (r.W + r.H) }
func (r Rect) String() string {
	return fmt.Sprintf("%s (%.1f x %.1f)", r.Name, r.W, r.H)
}
func (r *Rect) Scale(f float64) {
	r.W *= f
	r.H *= f
}

func (c Circle) Area() float64      { return math.Pi * c.R * c.R }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.R }
func (c Circle) String() string {
	return fmt.Sprintf("%s (radius %.1f)", c.Name, c.R)
}
func (c *Circle) Scale(f float64) {
	c.R *= f
}

func (t Triangle) Area() float64 {
	s := t.Perimeter() / 2
	return math.Sqrt(s * (s - t.A) * (s - t.B) * (s - t.C))
}
func (t Triangle) Perimeter() float64 { return t.A + t.B + t.C }
func (t Triangle) String() string {
	return fmt.Sprintf("%s (sides %.1f, %.1f, %.1f)", t.Name, t.A, t.B, t.C)
}
func (t *Triangle) Scale(f float64) {
	t.A *= f
	t.B *= f
	t.C *= f
}

func Largest(shapes []Shape) Shape {
	if len(shapes) == 0 {
		return nil
	}
	largest := shapes[0]
	for _, s := range shapes[1:] {
		if s.Area() > largest.Area() {
			largest = s
		}
	}
	return largest
}

func describe(s Shape) {
	switch v := s.(type) {
	case *Rect:
		fmt.Println("rectangle with width", v.W)
	case *Circle:
		fmt.Println("circle with radius", v.R)
	case *Triangle:
		fmt.Println("triangle with sides", v.A, v.B, v.C)
	default:
		fmt.Println("unknown shape")
	}
}

func main() {
	rect := &Rect{Named{"Rectangle"}, 4, 3}
	circle := &Circle{Named{"Circle"}, 2}
	triangle := &Triangle{Named{"Triangle"}, 3, 4, 5}

	shapes := []Shape{rect, circle, triangle}
	for _, s := range shapes {
		fmt.Printf("%v: area=%.2f perimeter=%.2f\n", s, s.Area(), s.Perimeter())
		describe(s)
	}

	fmt.Println("largest:", Largest(shapes))

	rect.Scale(3)
	fmt.Println("after scaling rectangle:", rect, "area =", rect.Area())
	fmt.Println("largest:", Largest(shapes))
}
