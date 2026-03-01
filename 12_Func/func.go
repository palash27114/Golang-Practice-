package main

// Topic: Functions in Go.
// Go functions can:
// - Take multiple parameters (same type can be grouped: a, b int)
// - Return multiple values (often value + error)
// - Be passed as values (functions are first-class)
// - Be used as higher-order functions (take or return functions)

import "fmt"

// Example: add two numbers.
func add(a, b int) int {
	return a + b
}

// Example: return multiple values (e.g. for errors or multiple results).
func getLanguages() (string, string, bool) {
	return "golang", "js", true
}

// Higher-order function: takes a function as parameter.
func process(fn func(a int) int) int {
	fmt.Println("Result of fn(1):", fn(1))
	return 1
}

func main() {
	// Step 1: Call a simple function.
	result := add(3, 5)
	fmt.Println(result)

	// Step 2: Multiple return values — use _ to ignore unwanted values.
	lang1, lang2, _ := getLanguages()
	fmt.Println(lang1, lang2)

	// Step 3: Pass a function as an argument (anonymous function).
	fn := func(a int) int {
		return a * 2
	}
	fmt.Println(process(fn))
}
