package main

import (
	"fmt"
	"sync"
)

var msg string
var wg sync.WaitGroup

func updateMessage(s string, mu *sync.Mutex) {
	defer wg.Done()
	mu.Lock()
	msg = s
	mu.Unlock()
}
func main() {
	msg = "Hello, world!"
	var mu sync.Mutex
	wg.Add(2)
	go updateMessage("Hello, universe!", &mu)
	go updateMessage("Hello, cosmos!", &mu)
	wg.Wait()
	fmt.Println(msg)
}
