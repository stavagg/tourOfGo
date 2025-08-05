package main

import (
	"fmt"
	"io"
	"strings"
	"time"
)

type MyError struct {
	When time.Time
	What string
}

func (e *MyError) Error() string {
	return fmt.Sprintf("at %v, %s", e.When, e.What)
}

func run() error {
	return &MyError{
		time.Now(),
		"it didn't work",
	}
}

func errPrint() {
	if err := run(); err != nil {
		fmt.Println(err)
	}
}

func readerPrint() {
	r := strings.NewReader("Hello, Reader!")
	b := make([]byte, 8)
	for {
		n, err := r.Read(b)
		fmt.Printf("n = %v err = %v b = %v\n", n, err, b)
		fmt.Printf("b[:n] = %q\n", b[:n]) // b[:n] для правильного вывода
		if err == io.EOF {
			break
		}
	}
}
