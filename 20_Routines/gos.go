package main

// Topic: Goroutines in Go.
// Goroutines are lightweight threads managed by the Go runtime.
// Key points:
// - Start with: go functionName(args)
// - Main program exits when main() returns — goroutines are not waited on by default
// - Use sync.WaitGroup to wait for goroutines to finish
// - wg.Add(1) before starting, wg.Done() when finished, wg.Wait() to block

import (
	"fmt"
	"sync"
)

func task(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("Doing task", id)
}

func main() {
	var wg sync.WaitGroup

	// Step 1: Launch multiple goroutines.
	for i := 0; i <= 10; i++ {
		wg.Add(1)
		go task(i, &wg)
	}

	// Step 2: Wait for all goroutines to complete before main exits.
	wg.Wait()
	fmt.Println("All tasks done")
}
