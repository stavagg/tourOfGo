package main

import (
	"fmt"
	"math"
)

type I interface {
	M()
}

type T struct {
	S string
}

func (t *T) M() {
	if t == nil {
		fmt.Println("<nil>")
		return
	}
	fmt.Println(t.S)
}

type F float64

func (f F) M() {
	fmt.Println(f)
}

func interfaceCase1() {
	var i I
	i = &T{"Hello"}
	describe(i)
	i.M()
	i = F(math.Pi)
	describe(i)
	i.M()
	var inter interface{} // example of empty interface
	describeInter(inter)
	inter = 42
	describeInter(inter)
}

func typeAssertionsEx() {
	var w interface{} = "string"
	s := w.(string)
	fmt.Println(s) // string
	s, ok := w.(string)
	fmt.Println(s, ok) // string true
	f, ok := w.(float64)
	fmt.Println(f, ok) // 0 false
	// f = w.(float64) // panic
	// fmt.Println(f) // cuz no check
	if f, ok := w.(float64); ok { // safety variant here
		fmt.Println(f)
	} else {
		fmt.Println("i does not contain float64")
	}
}

func describe(i I) {
	fmt.Printf("(%v, %T)\n", i, i)
}

func describeInter(i interface{}) {
	fmt.Printf("(%v, %T)\n", i, i)
}

func switchCase(p interface{}) {
	switch v := p.(type) {
	case int:
		fmt.Printf("Twice %v is %v\n", v, v*2)
	case string:
		fmt.Printf("%q is %v bytes long\n", v, len(v))
	default:
		fmt.Println("I don't know this type man")
	}
}

func printSwitch() {
	switchCase(21)
	switchCase("1488")
	switchCase(true)
}

type Person struct {
	Name string
	Age  int
}

// Метод String для типа Person реализует интерфейс fmt.Stringer
func (p Person) String() string {
	return fmt.Sprintf("%v (%v years)", p.Name, p.Age)
}

func stringersCase() {
	a := Person{"ARTHUR DENT", 42}
	z := Person{"Zaphod Beeblebrox", 9001}
	fmt.Println(a, z)
}
