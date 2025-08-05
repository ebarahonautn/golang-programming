package main

import (
	"fmt"
)

func main() {
	msg := make(chan int, 10)
	done := make(chan bool)

	go func() {
		for {
			i, work := <-msg
			if work {
				fmt.Printf("Message %v processed!\n", i)
			} else {
				fmt.Println("All messages processed")
				//Tell goroutine we are done
				done <- true
				return
			}
		}
	}()
	for i := 1; i <= 5; i++ {
		msg <- i
		fmt.Printf("Message %v sent to be processed\n", i)
	}
	close(msg)
	fmt.Println("Processing complete")
	<-done
}
