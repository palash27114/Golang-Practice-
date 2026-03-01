package main

// Topic: Generics in Go (type parameters).
// Generics let you write functions and types that work with multiple types.
// Key points:
// - Type parameters: func name[T constraint](args) ...
// - comparable: types that support == and != (int, string, etc.)
// - any: any type (like interface{})
// - Constraints limit which types can be used

import "fmt"

// printSlice works with any slice whose element type is comparable.
// T comparable means: T can be int, string, bool, etc. (not slices or maps).
func printSlice[T comparable](items []T, name string) {
	for _, item := range items {
		fmt.Println(item, name)
	}
}

func main() {
	// Step 1: Use with []int.
	p := []int{1, 2, 3, 4}
	printSlice(p, "numbers")

	// Step 2: Use with []string — same function, different type.
	langs := []string{"Go", "TypeScript", "Rust"}
	printSlice(langs, "languages")

	// Step 3: Use with []bool.
	z := []bool{true, false}
	printSlice(z, "flags")
}
