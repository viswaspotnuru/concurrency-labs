// Declare a normal executable Go package. main is the entry point for this program.
package main

import (
	// bufio provides buffered input functions for reading a complete line.
	"bufio"
	// fmt provides printing and formatted input functions.
	"fmt"
	// os provides access to standard input.
	"os"
	// strings provides text operations such as trimming and converting text to uppercase.
	"strings"
)

// shout listens for text on ping, transforms it, and sends the result through pong.
//
// ping is a receive-only channel ("<-chan string"): shout may receive values from
// it, but cannot send values to it or close it.
//
// pong is a send-only channel ("chan<- string"): shout may send values through it,
// but cannot receive values from it or inspect it with a receive operation.
// Directional channel types make the goroutine's role explicit and prevent misuse.
func shout(ping <-chan string, pong chan<- string) {
	// An infinite loop lets shout process every value sent to ping until ping closes.
	for {
		// Receive a value and its status from ping.
		// s contains the received string.
		// ok is true when a value was received, and false when ping is closed
		// and contains no more values.
		s, ok := <-ping

		// If ping has closed and is empty, no more messages can arrive.
		// Returning also ends this goroutine.
		if !ok {
			return
		}

		// strings.ToUpper converts s to uppercase.
		// fmt.Sprintf combines the uppercase text with exclamation marks.
		// pong <- sends the final string to the goroutine or function receiving pong.
		pong <- fmt.Sprintf("%s!!!", strings.ToUpper(s))
	}
}

func main() {
	// ping and pong are bidirectional channels with no capacity.
	// They are created locally and passed to shout, which narrows ping and pong
	// to receive-only and send-only types inside the shout function.
	// A send to an unbuffered channel waits until another goroutine is receiving.
	ping := make(chan string)
	pong := make(chan string)

	// Start shout concurrently as a goroutine.
	// Main continues immediately and may send or receive through the channels.
	go shout(ping, pong)

	// Prompt the user and read a complete line from standard input.
	// Reader.ReadString reads until newline and keeps spaces in the message.
	fmt.Print("Enter a string: ")
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error reading input:", err)
		close(ping)
		return
	}

	// Trim removes the newline and any leading or trailing whitespace.
	input = strings.TrimSpace(input)

	// Send the user's message to the ping channel.
	// This send completes only after shout's receive operation is ready.
	ping <- input

	// Receive shout's transformed response from pong.
	// This receive waits until shout sends a value through pong.
	response := <-pong

	// Print the value returned by shout.
	fmt.Println("Response:", response)

	// The sender should close a channel when it will not send more values.
	// ping is owned and closed by main, so close ping after the final send.
	// The receive loop in shout detects ping's closure and returns.
	close(ping)

	// pong is send-only inside shout, so shout owns its sender lifecycle.
	// It is not closed here because this function is receiving and only the ping
	// sender needs to signal that no more input values will arrive.
}
