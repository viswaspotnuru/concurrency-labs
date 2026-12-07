package main

import (
	"fmt"
	"time"
)

func server1(ch chan<- string) {
	time.Sleep(1 * time.Second)
	ch <- "response from server 1"
}

func server2(ch chan<- string) {
	time.Sleep(2 * time.Second)
	ch <- "response from server 2"
}

func main() {
	ch1 := make(chan string)
	ch2 := make(chan string)

	go server1(ch1)
	go server2(ch2)

	for i := 0; i < 2; i++ {
		select {
		case s1 := <-ch1:
			fmt.Println("Case 1:", s1)
		case s2 := <-ch2:
			fmt.Println("Case 2:", s2)
		case <-time.After(3 * time.Second):
			fmt.Println("Timed out waiting for servers")
			return
		}
	}
}
