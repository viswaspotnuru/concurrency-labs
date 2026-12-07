package main

import (
	"fmt"
	"time"
)

func listenToChan(ch <-chan int) {
	for i := range ch {
		fmt.Println("Got", i, "from channel")
		time.Sleep(500 * time.Millisecond) // Simulate slow worker
	}
}

func main() {
	// Buffer size of 5: can hold 5 ints without a receiver reading yet
	ch := make(chan int, 5)

	go listenToChan(ch)

	for i := 1; i <= 10; i++ {
		fmt.Println("Sending", i, "to channel...")
		ch <- i // Instant for first 5; blocks once buffer is full
		fmt.Println("Sent", i, "to channel!")
	}

	close(ch)
	time.Sleep(3 * time.Second) // Give worker time to drain remaining items
}
