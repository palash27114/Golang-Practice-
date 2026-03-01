package main

// Topic: The range keyword — iterating over data structures.
// Use range in for loops to iterate over:
// - Slices and arrays: get index and value
// - Maps: get key and value (order is random)
// - Strings: get byte index and rune (Unicode code point)
// - Channels: receive values until closed

import "fmt"

func main() {
	// Step 1: Range over a slice — index and value.
	nums := []int{1, 2, 3, 4}
	var sum int = 0
	for i, num := range nums {
		sum += num
		fmt.Println("Index:", i, "Value:", num)
	}
	fmt.Println("Sum:", sum)

	// Step 2: Range over a map — key and value (order is not guaranteed).
	m := map[string]int{"first": 2, "second": 1}
	for k, v := range m {
		fmt.Println("Key:", k, "Value:", v)
	}

	// Step 3: Range over a string — index (byte position) and rune (Unicode code point).
	// Multi-byte characters (e.g. emoji) span multiple bytes, so index may jump.
	for i, c := range "golang" {
		fmt.Println("Byte index:", i, "Rune:", c, "As string:", string(c))
	}
}
