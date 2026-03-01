package main

// Topic: Closures in Go.
// A closure is a function that "captures" variables from its enclosing scope.
// The inner function keeps access to those variables even after the outer
// function returns. Useful for stateful functions, callbacks, and generators.

import "fmt"

// counter returns a function that increments and returns its internal count.
// Each call to counter() creates a new closure with its own count variable.
func counter() func() int {
	var count int = 0
	return func() int {
		count += 1
		return count
	}
}

func main() {
	// Step 1: Create a closure and call it multiple times.
	// The count variable is "closed over" — it persists between calls.
	increment := counter()
	fmt.Println(increment()) // 1
	fmt.Println(increment()) // 2
	fmt.Println(increment()) // 3

	// Step 2: A new counter has its own separate state.
	increment2 := counter()
	fmt.Println(increment2()) // 1 (fresh start)
}
