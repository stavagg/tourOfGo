package main

import (
	"fmt"
	"math"
	"math/cmplx"
	"math/rand"
	"time"
)

var isEnabled, isTested bool

const Pi = 3.14 // const can't be declared using := syntax

var (
	ToBe   bool       = false
	MaxInt uint64     = 1<<64 - 1            // единица сдвигается на 64 бита влево, после -1 получается самое большое число в голанге
	z      complex128 = cmplx.Sqrt(-5 + 12i) // комплексные числа которые только в физике юзает по сути
)

func f(x float64, y float64) float64 {
	return math.Pow(x, y)
}

func naked_return(sum int) (x, y int) {
	x = sum * 2
	y = sum - 4
	return
}

func RandPrint() {
	rand.Seed(time.Now().UnixNano()) // Добавлено для воспроизводимости случайных чисел
	fmt.Println(3 / 2)
	isPalindrome(666)
	fmt.Println("Hello world!")
	fmt.Println("6969")
	fmt.Println("Yoooo damn ur dick is ", rand.Intn(3))
	var x, y int = 4, 56
	fmt.Println(math.Pi)
	fmt.Println(f(2, 6), y, x)
	fmt.Println(naked_return(66))
	fmt.Println(isEnabled, isTested)
}

func main() {
	// greeting()
	// RandPrint()
	// demoloop()
	// pow(3, 3, 10)
	// pow(3, 2, 10)
	// Sqrt(2)
	// os()
	// defer_use()
	// pointers()
	// structs()
	// arrays()
	// slicess()
	// slice_case()
	// tic_tac_toe()
	// for_range_case2()
	// random_map()
	// maps_operations()
	// adder_print()
	// MethodPrint()
	// interfaceCase1()
	// printSwitch()
	// stringersCase()
	// errPrint()
	readerPrint()

	// := is available only in functions
}
