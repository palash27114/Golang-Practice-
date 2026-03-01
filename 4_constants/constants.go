package main

// Topic: Constants in Go (single and grouped declarations).
// Constants hold values that do not change at runtime. They are useful
// for configuration values, limits, and other fixed data.

import "fmt"

func main() {
	// Grouped constant declaration: declare multiple related constants together.
	const (
		port = 5000
		host = "localhost"
	)

	fmt.Println(port, host)

	// Single constant with an explicit type.
	const name string = "golang"
	fmt.Println(name)

	// NOTE:
	// - Constants must be assigned a value known at compile time.
	// - You cannot use the shorthand `:=` syntax with constants.
}
