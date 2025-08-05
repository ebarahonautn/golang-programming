package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("Running in main routine")
	go g1()
	time.Sleep(10 * time.Microsecond)
	fmt.Println("Exited from main routine")
}

func g1() {
	fmt.Println("Running in goroutine g1")

}
