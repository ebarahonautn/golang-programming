package main

import (
	"fmt"
)

func main() {
	x := 1
	y := 2
	fmt.Printf("Adding %v and %v\n", x, y)
	fmt.Println("Result from operation:", Add(x, y))
}

func Add(a, b int) int {
	return a + b
}