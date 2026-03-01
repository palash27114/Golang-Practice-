package main

// Topic: Channels in Go.
// Channels are typed conduits for sending and receiving values between goroutines.
// Key points:
// - make(chan T) creates an unbuffered channel
// - ch <- v sends; v := <-ch receives (blocking for unbuffered)
// - close(ch) signals no more sends; range over ch receives until closed
// - select waits on multiple channels (like switch for channels)
// - <-chan T is receive-only; chan<- T is send-only

import (
	"fmt"
	// "time"
)

func task(done chan bool) {
	defer func() { done <- true }()
	fmt.Println("Processing...")
}

func main() {
	// Step 1: Basic send and receive.
	messageChannel := make(chan string)
	go func() {
		messageChannel <- "ping"
	}()
	received := <-messageChannel
	fmt.Println(received)

	// Step 2: Multiple channels with select.
	chan1 := make(chan int)
	chan2 := make(chan string)

	go func() {
		chan1 <- 10
	}()

	go func() {
		chan2 <- "pong"
	}()

	for i := 0; i < 2; i++ {
		select {
		case chan1Val := <-chan1:
			fmt.Println("From chan1:", chan1Val)
		case chan2Val := <-chan2:
			fmt.Println("From chan2:", chan2Val)
		}
	}

	// Step 3: done channel to signal completion.
	done := make(chan bool)
	go task(done)
	<-done
	fmt.Println("Task finished")

	// Step 4: Buffered channel (optional) — can send without immediate receiver.
	// buffered := make(chan int, 2)
	// buffered <- 1
	// buffered <- 2
	// fmt.Println(<-buffered, <-buffered)
}
