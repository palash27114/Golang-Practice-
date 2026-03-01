package main

// Topic: For loops in Go.
// Go has only one looping construct: the `for` loop. It can be used as:
// - A "while" loop (condition only)
// - A classic C-style for loop (init; condition; post)
// - An infinite loop (no condition)
// - A range loop over slices, maps, strings, or (Go 1.22+) integers

import "fmt"

func main() {
	// Step 1: "While" style loop — loop while a condition is true.
	i := 1
	for i <= 3 {
		fmt.Println(i)
		i++
	}

	// Step 2: Infinite loop (commented out — uncomment to run).
	// Be careful: this runs forever until you stop the program (Ctrl+C).
	// for {
	// 	fmt.Println("infinite")
	// }

	// Step 3: Classic for loop — init, condition, and post in one line.
	for i := 0; i < 3; i++ {
		fmt.Println(i)
	}

	// Step 4: Range over an integer (Go 1.22+).
	// Iterates from 0 to 32 (33 iterations). Useful for repeating N times.
	for i := range 33 {
		fmt.Println(i)
	}
}
