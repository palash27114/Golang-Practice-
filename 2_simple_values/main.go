package main

// Topic: Basic value types in Go (ints, strings, booleans, and floats).
// This example shows how to work with the most common built-in types
// and how they look when printed.

import "fmt"

func main() {
	// Integer arithmetic: the result is another int.
	fmt.Println(1 + 1)

	// String values: text wrapped in double quotes.
	fmt.Println("hello")

	// Boolean values: either true or false.
	fmt.Println(true)

	// Floating-point numbers: decimals are written with a dot.
	fmt.Println(10.5)

	// Division of two float values produces a float result.
	fmt.Println(7.0 / 3.0)

	// NOTE: You cannot add a string and a number directly in Go.
	// For example, this will NOT compile:
	// fmt.Println("hello" + 2)
	// You must convert the number to a string if you want to concatenate.
}