package main

// Topic: Mutex (mutual exclusion) in Go.
// Use sync.Mutex to protect shared data from concurrent access.
// Key points:
// - Lock() before accessing shared state; Unlock() when done
// - defer mu.Unlock() ensures unlock even on panic or early return
// - Without a mutex, concurrent writes cause data races (undefined behavior)
// - sync.RWMutex allows multiple readers or one writer

import (
	"fmt"
	"sync"
)

type post struct {
	views int
	mu    sync.Mutex
}

func (p *post) inc(waiter *sync.WaitGroup) {
	p.mu.Lock()
	defer p.mu.Unlock()
	defer waiter.Done()

	p.views += 1
}

func main() {
	var wait sync.WaitGroup
	post1 := post{views: 0}

	// Step 1: Run many goroutines that increment views concurrently.
	// Without the mutex, we would get a data race and wrong results.
	for i := 0; i < 100; i++ {
		wait.Add(1)
		go post1.inc(&wait)
	}

	wait.Wait()
	fmt.Println("Total views:", post1.views)
}
