package main

import (
	"fmt"
	"math"
)

type Vertex_method struct {
	X, Y float64
}

func (v Vertex_method) Abs() float64 { // a method is just a function with a receiver argument (here it's v).
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}

type MyFloat float64

func (f MyFloat) Abs() float64 {
	if f < 0 {
		return float64(-f)
	}
	return float64(f)
}

func MethodPrint() {
	v := Vertex_method{3, 4}
	fmt.Println(v.Abs())
	f := MyFloat(-math.Sqrt2)
	fmt.Println(f.Abs())
}
