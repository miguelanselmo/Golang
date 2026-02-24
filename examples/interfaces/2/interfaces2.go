package interfaces

import "fmt"

type Draw interface {
	Draw()
}

type Circle struct {
	Radius int
}

func (c *Circle) Draw() {
	fmt.Printf("Drawing a circle with radius: %d\n", c.Radius)
}

type Square struct {
	Side int
}

func (s *Square) Draw() {
	fmt.Printf("Drawing a square with side: %d\n", s.Side)
}

func renderShape(d Draw) {
	d.Draw()
}

func MainDraw() {
	circle := &Circle{Radius: 5}
	square := &Square{Side: 10}
	renderShape(circle)
	renderShape(square)
}
