package main

import (
	"fmt"

	m "example.local/calc/math"
)

func main() {

	fmt.Println(m.Add(2, 3))
	fmt.Println(m.Pi)
	fmt.Println(m.Avg([]float64{1, 2, 3, 4, 5}))
}
