package main

import (
	"fmt"
	"time"
)

func main() {
	for i := range 5 {
		f := func(i int) {
			fmt.Println("i = ", i)
		}
		go f(i)
	}
	time.Sleep(10 * time.Millisecond) // Wait for goroutines to finish
}
