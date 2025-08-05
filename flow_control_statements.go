package main

import (
	"fmt"
	"math"
	"runtime"
	"time"
)

func demoloop() {
	sum := 1
	for sum <= 1000 {
		sum += sum
		fmt.Println("Current sum:", sum) // Добавлено для отслеживания
		if sum > 1000 {
			break
		}
	}
	fmt.Println("Final sum:", sum)
}

func pow(x, n, lim float64) float64 {
	if v := math.Pow(x, n); v <= lim {
		return v
	} else {
		fmt.Printf("%g >= %g\n", v, lim)
	}
	return lim
}

func Sqrt(x float64) float64 {
	z := x
	priv := 0.0
	for i := 0; i < 10; i++ {
		priv = z
		z -= (z*z - x) / (2 * z)
		if math.Abs(priv-z) <= 0.0005 {
			fmt.Println("End", i+1)
			return z
		}
	}
	return z
}

func os() {
	fmt.Print("Go runs on ")
	switch os := runtime.GOOS; os {
	case "darwin":
		fmt.Println("MacOS")
	case "linux":
		fmt.Println("Linux")
	default:
		fmt.Printf("%s.\n", os)
	}
}

func greeting() {
	t := time.Now()
	switch {
	case t.Hour() < 12:
		fmt.Println("Good morning!")
	case t.Hour() < 17:
		fmt.Println("Good afternoon!")
	default:
		fmt.Println("Good evening!")
	}
}

func defer_use() {
	defer fmt.Println("world!")
	fmt.Print("Hello ")
}
