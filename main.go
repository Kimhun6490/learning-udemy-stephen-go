package main

type triangle struct {
	base   float64
	height float64
}
type square struct {
	side float64
}

type shape interface {
	area() float64
}

func main() {
	t := triangle{base: 5, height: 10}
	s := square{side: 4}

	printArea(t)
	printArea(s)
}

func printArea(s shape) {
	println("Area:", s.area())
}

func (t triangle) area() float64 {
	return 0.5 * t.base * t.height
}

func (s square) area() float64 {
	return s.side * s.side
}
