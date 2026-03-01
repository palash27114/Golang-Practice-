package main

// Topic: Variables in Go (declaring, initializing, and shorthand syntax).
// This example compares the explicit `var` form with the shorthand `:=`
// and shows typical variable types you will use.

import "fmt"

func main() {
	// Explicit declaration with type:
	// var name string = "golang"

	// Type inference with var:
	// var name = "golang"

	// Declare an int variable with an initial value.
	var age int = 19

	// Shorthand declaration (only inside functions).
	// The compiler infers the type from the value.
	name := "golang"

	// Use a 32-bit float type explicitly.
	var price float32 = 50.5

	// Print all variable values.
	fmt.Println(name)
	fmt.Println(age)
	fmt.Println(price)

	// NOTE:
	// - Use `var` when you need the zero value or want to specify the type explicitly.
	// - Use `:=` when declaring and initializing a variable in one step inside a function.
}