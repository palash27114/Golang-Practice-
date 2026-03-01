package main

// Topic: Maps in Go.
// Maps are key-value stores (like HashMap in Java or dict in Python).
// Key points:
// - Keys must be comparable (no slices, maps, or funcs as keys)
// - Accessing a missing key returns the zero value for the value type
// - Use the two-value form (value, ok) to check if a key exists
// - Maps are reference types: passing to a function can modify the original

import (
	"fmt"
	"maps"
)

func main() {
	// Step 1: Create a map with make.
	m := make(map[string]string)

	// Step 2: Set and get elements.
	m["Name"] = "golang"
	m["Area"] = "hello"
	fmt.Println(m["Name"])

	// Step 3: Accessing a missing key returns the zero value ("" for string).
	// This does NOT tell you if the key existed!
	fmt.Println("Missing key:", m["hell"])
	fmt.Println("Length (number of keys):", len(m))

	// Step 4: Delete a key.
	delete(m, "Area")
	fmt.Println("After delete:", len(m))

	// Step 5: Clear all keys (Go 1.21+).
	// clear(m)

	// Step 6: Map literal and two-value form to check key existence.
	m2 := map[string]int{"price": 2, "phone": 3}
	k, ok := m2["phone"]
	if ok {
		fmt.Println("Key exists, value:", k)
	} else {
		fmt.Println("Key not found")
	}

	// Step 7: Compare two maps with maps.Equal (Go 1.21+).
	m1 := map[string]int{"price": 3, "phones": 3}
	m2b := map[string]int{"price": 33, "phones": 3}
	fmt.Println("Maps equal?", maps.Equal(m1, m2b))
}
