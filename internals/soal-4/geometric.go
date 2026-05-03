package soal4

import "math"

type Geometric interface {
	Area() float64
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

type Rectangle struct {
	Height, Width float64
}

func (r Rectangle) Area() float64 {
	return r.Height * r.Width
}

func Calculator(geometrics []Geometric) float64 {
	total := 0.0
	for _, result := range geometrics {
		total += result.Area()
	}
	return total
}
