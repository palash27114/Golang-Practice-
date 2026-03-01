package main

// Topic: If and else in Go.
// Go's if statements work like other languages, but with a few twists:
// - No parentheses around the condition (but braces are required)
// - Optional "short statement" before the condition (e.g., declare a variable)
// - Go does NOT have a ternary operator (? :) — use if/else instead

import "fmt"

func main() {
	// Step 1: Basic if / else if / else.
	age := 15
	if age >= 18 {
		fmt.Println("Person is adult")
	} else if age == 15 {
		fmt.Println("Age is 15")
	} else {
		fmt.Println("Not adult")
	}

	// Step 2: Combining conditions with && (and) and || (or).
	user := "admin"
	hasPermission := true
	if user == "admin" && hasPermission {
		fmt.Println("Yes, access granted")
	}

	// Step 3: Short statement before the condition.
	// The variable declared here is only in scope inside the if/else blocks.
	if score := 85; score >= 80 {
		fmt.Println("Passed")
	}
}
