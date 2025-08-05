package main

import (
	"fmt"
	"runtime"
	"sync"
)

func main() {
	runtime.GOMAXPROCS(runtime.NumCPU()) // Limit to one CPU core for demonstration

	var counter int
	var mu sync.Mutex
	var wg sync.WaitGroup

	inc := func() {
		mu.Lock()
		defer mu.Unlock()
		counter++
		fmt.Println("Incremented counter to", counter)
	}

	dec := func() {
		mu.Lock()
		defer mu.Unlock()
		counter--
		fmt.Println("Decremented counter to", counter)
	}

	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			inc()
		}()
	}
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			dec()
		}()
	}
	wg.Wait()
	fmt.Println("Final counter value:", counter)
}
