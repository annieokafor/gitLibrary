package main

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
}

type Rectangle struct {
	width, length float64
}
type Triangle struct {
	base, height float64
}
type Circle struct {
	radius float64
}

func (r Rectangle) Area() float64 {
	return r.width * r.length
}

func (t Triangle) Area() float64 {
	return t.base * t.height
}

func (c Circle) Area() float64 {
	return math.Pi * c.radius * c.radius
}
func CalculateArea(s Shape) float64 {
	return s.Area()
}

func main() {
	rect := Rectangle{length: 46, width: 10}
	circ := Circle{radius: 10}
	tri := Triangle{base: 10, height: 10}
	fmt.Println(
		"Rectangle Area:",
		CalculateArea(rect),
	)
	fmt.Println(
		"Circle  Area:",
		CalculateArea(circ),
	)

	fmt.Println(
		"Triangle Area",
		CalculateArea(tri),
	)
}
