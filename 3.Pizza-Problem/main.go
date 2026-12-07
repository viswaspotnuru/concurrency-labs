package main

import (
	"fmt"
	"sync"
	"time"
)

// pizzaShop represents the shared resource between the producer and consumers.
// The orders channel carries each pizza from the chef goroutine to a customer goroutine.
type pizzaShop struct {
	orders chan string
}

// newPizzaShop creates a pizza shop with an unbuffered channel.
// An unbuffered channel has no internal queue: send() waits until a customer is ready
// to receive, and receive() waits until the chef has another pizza to send.
func newPizzaShop() *pizzaShop {
	return &pizzaShop{
		orders: make(chan string),
	}
}

// makePizzas is the producer goroutine. It creates pizzas, sends them through the
// shared channel, and closes the channel once every pizza has been delivered.
func (shop *pizzaShop) makePizzas(count int, wg *sync.WaitGroup) {
	// wg.Done() always runs when this goroutine returns. This tells main that the
	// chef has finished, even if a future return statement is added here later.
	defer wg.Done()

	// Loop over the requested number of pizzas. i is the pizza's order number.
	for i := 1; i <= count; i++ {
		pizza := fmt.Sprintf("pizza #%d", i)
		fmt.Printf("Chef: making %s\n", pizza)

		// Sending blocks until one of the customer goroutines receives the pizza.
		// Only then does execution continue and the chef can make the next pizza.
		shop.orders <- pizza

		// Slow down production slightly so the concurrent output is easier to observe.
		time.Sleep(100 * time.Millisecond)
	}

	// Closing a channel signals all receivers that no more pizza will be sent.
	// Closed channels remain readable; each receive loop then exits when its
	// existing buffered or immediately available values have been consumed.
	close(shop.orders)
}

// eat is a consumer goroutine. Each customer receives available pizzas from the
// shared channel and exits only after the producer closes it and all pizzas are gone.
func (shop *pizzaShop) eat(id int, wg *sync.WaitGroup) {
	// Defer wg.Done() so this customer reports completion when the loop is finished.
	defer wg.Done()

	// Range repeatedly receives from orders. After each receive, pizza contains
	// the next value. The loop automatically stops when the channel is closed
	// and no values remain. Receiving in several goroutines distributes work
	// between customers according to which one is ready first.
	for pizza := range shop.orders {
		fmt.Printf("Customer %d: eating %s\n", id, pizza)
		time.Sleep(150 * time.Millisecond)
	}

	// This confirms that the receive loop exited because the shop closed the channel.
	fmt.Printf("Customer %d: no more pizza\n", id)
}

func main() {
	// Create the shop before starting goroutines so every goroutine shares the
	// exact same orders channel.
	shop := newPizzaShop()

	// A WaitGroup tracks the goroutines main needs to wait for. Its counter is
	// increased before each goroutine starts and decreased by wg.Done() on exit.
	var wg sync.WaitGroup

	// The producer is one goroutine, so add exactly 1 to the wait-group counter.
	wg.Add(1)
	// go starts makePizzas concurrently. It creates eight pizzas in the background.
	go shop.makePizzas(8, &wg)

	// Three consumer goroutines will compete to receive pizzas from the channel.
	const customers = 3

	// Add 3 before starting those goroutines, because each consumer calls Done once.
	// This must happen before wg.Wait() to avoid an invalid or premature wait count.
	wg.Add(customers)
	for id := 1; id <= customers; id++ {
		// Give each customer a separate ID while all of them share the same shop channel.
		go shop.eat(id, &wg)
	}

	// Wait blocks main until the producer and all three customers call wg.Done().
	// In this example, every customer can finish only after the channel is closed
	// and the shop's 8 pizzas have been received and eaten.
	wg.Wait()
	fmt.Println("Pizza shop closed")
}
