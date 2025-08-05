package main

import (
	"fmt"
	"strings"
)

type Vertex struct {
	x int
	y int
}

type Vertex_maps struct {
	Lat, Long float64
}

var (
	v1 = Vertex{1, 2}
	v2 = Vertex{x: 1} // y:0 is implicit
	v3 = Vertex{}
	p  = &Vertex{1, 2} // has type *Vertex which means that p is pointer to a Vertex struct
	a  [3]string
	m  map[string]Vertex_maps // 1st making map
)

var x = map[string]Vertex_maps{
	"Google": {14.88, 6.9}, // 2nd making map
}

func pointers() {
	i := 42
	p := &i // = var p *int
	// zero value to pointers is nil
	fmt.Println(*p, "is value that I printed with pointer")
	fmt.Println(p, "is value's address")
	// also I can change value with using pointers
	*p = 69
	fmt.Println(i, "is new value")
}

func structs() {
	// struct is a collection of fields
	fmt.Println(Vertex{1, 2})
	v := Vertex{1, 2}
	v.x = 4
	fmt.Println(v.x) // struct fields are accessed using a dot
	pointer := &v    // struct fields can be accessed through a struct pointer
	pointer.x = 1e2
	fmt.Println(pointer.x)
	fmt.Println(v1, v2, v3, p, "are 3 structs and 1 pointer")
}

func arrays() {
	a[0] = "Hello"
	a[1] = "world"
	a[2] = "!"
	fmt.Println(a)
	fmt.Println(a[0], a[1], a[2])
}

func slicess() {
	primes := [6]int{1, 2, 3, 4, 5, 6}
	var s []int = primes[1:4] // a slice doesn't store any data
	// it's just describe a section of an underlying array
	fmt.Println(s)
	names := [4]string{
		"John",
		"Paul",
		"George",
		"Ringo",
	}
	fmt.Println(names)
	a := names[0:2]
	b := names[1:3]
	fmt.Println(a, b)
	b[0] = "XXX"      // we change value in one of the slices
	fmt.Println(a, b) // other slice see this change
	fmt.Println(names)
}

func slice_literals() {
	r := []bool{true, false, true, true, false, true}
	fmt.Println(r) // a slice literal is like an array literal without the length
	s := []struct {
		i int
		b bool
	}{
		{2, true},
		{3, false},
		{5, true},
		{7, true},
		{11, false},
		{13, true},
	}
	fmt.Println(s)
}

func slice_case1() {
	s := []int{2, 3, 5, 7, 11, 13}
	s = s[1:4] // give elements from 1st index (inclusive) to 4th index (not inclusive)
	fmt.Println(s)
	s = s[:2] // give elements from past slice to 2nd (not inclusive)
	fmt.Println(s)
	s = s[1:] // give elements from index 1
	fmt.Println(s)
}

func slice_case2() {
	s := []int{2, 3, 5, 7, 11, 13}
	printSlice(s) // len=6 cap=6 [2 3 5 7 11 13]
	s = s[:0]     // берем до нулевого элемента, считаем с нулевого
	printSlice(s) // len=0 cap=6 []
	s = s[:4]
	printSlice(s) // len=4 cap=6 [2 3 5 7]
	s = s[2:]     // берем с 2 элемента
	printSlice(s) // len=2 cap=4 [5 7]
	// capacity уменьшилась, тк считаем с 1го по 5й индексы
}

func slice_make() {
	a := make([]int, 5)
	printSlice(a) // a len=5 cap=5 [0 0 0 0 0]
	b := make([]int, 0, 5)
	printSlice(b) // b len=0 cap=5 []
	c := b[:2]
	printSlice(c) // c len=2 cap=5 [0 0]
	d := c[2:5]
	printSlice(d) // d len=3 cap=3 [0 0 0]
}

func tic_tac_toe() {
	board := [][]string{ // slice that contain any slices
		{"_", "_", "_"},
		{"_", "_", "_"},
		{"_", "_", "_"},
	}
	// The players take turns - ходят по очереди
	board[0][0] = "X"
	board[2][2] = "O"
	board[1][2] = "X"
	board[1][0] = "O"
	board[0][2] = "X"
	for i := 0; i < len(board); i++ {
		fmt.Printf("%s\n", strings.Join(board[i], " "))
	}
}

func appending_to_a_slice() {
	var s []int
	printSlice(s) // len=0 cap=0 []
	// append works on nil slices
	s = append(s, 0)
	printSlice(s) // len=1 cap=1 [0]
	// We can add more than one element at a time
	s = append(s, 1, 2, 3, 4)
	printSlice(s) // len=5 cap=6 [0 1 2 3 4]
}

func for_range_case1() {
	var pow = []int{1, 2, 4, 8, 16, 32, 64, 128}
	for i, v := range pow {
		fmt.Printf("2**%d = %d\n", i, v)
	}
}

func for_range_case2() {
	pow := make([]int, 10)
	for i := range pow {
		pow[i] = 1 << uint(i) // == 2**i - побитовый сдвиг числа на единицу влево
	}
	for _, value := range pow { // we can skip index or value by '_'
		fmt.Printf("%d\n", value)
	}
}

// import "golang.org/x/tour/pic"
func Pic(dx, dy int) [][]uint8 { // работает лишь на сайте голанга, тк нужно импортировать пакет с сайта (строка выше)
	ss := make([][]uint8, dy)
	for y := 0; y < dy; y++ {
		s := make([]uint8, dx)
		for x := 0; x < dx; x++ {
			s[x] = uint8(69*x + 52*y)
		}
		ss[y] = s
	}
	return ss
}

func random_map() {
	m = make(map[string]Vertex_maps)
	m["Bell Labs"] = Vertex_maps{
		40.6843, -74.39967,
	}
	fmt.Println(m["Bell Labs"])
	fmt.Println(x["Google"])
}

func maps_operations() {
	map1 := make(map[string]int)
	map1["Answer"] = 42
	fmt.Println("The value: ", map1["Answer"])
	map1["Answer"] = 48
	fmt.Println("The value: ", map1["Answer"])
	delete(map1, "Answer") // Исправлено: delete на правильной мапе
	fmt.Println("The value: ", map1["Answer"])
	v, ok := map1["Answer"]
	fmt.Println("The value: ", v, "Present?", ok) // Present meaning "Присутствует?"
}

func adder() func(int) int {
	sum := 0
	return func(x int) int {
		sum += x
		return sum
	}
}

func adder_print() {
	pos, neg := adder(), adder()
	for i := 0; i < 10; i++ {
		fmt.Println(
			pos(i),
			neg(-1*i),
		)
	}
}

func printSlice(s []int) {
	fmt.Printf("len=%d cap=%d %v\n", len(s), cap(s), s)
}
