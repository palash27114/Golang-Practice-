package main

// Topic: Arrays in Go.
// Arrays are fixed-size sequences of the same type.
// Key points:
// - Size is part of the type: [4]int is different from [5]int
// - Uninitialized elements get the zero value (0 for int, "" for string, false for bool)
// - Use when you need fixed size, memory optimization, or constant-time access
// - In practice, slices are used more often than arrays

import "fmt"

func main() {
	// Step 1: Declare an array of 4 ints (all zeros initially).
	var nums [4]int
	fmt.Println("Length:", len(nums))
	fmt.Println("Values:", nums)

	// Step 2: Set and read individual elements.
	nums[0] = 1
	fmt.Println("First element:", nums[0])

	// Step 3: Array of bools (default false).
	var vals [2]bool
	fmt.Println(vals)

	// Step 4: Array of strings (default "").
	var name [3]string
	name[1] = "golang"
	fmt.Println(name)

	// Step 5: Initialize with values in one line.
	n := [3]int{1, 2, 3}
	fmt.Println(n)

	// Step 6: 2D array (array of arrays).
	num2d := [2][2]int{{1, 2}, {2, 3}}
	fmt.Println(num2d)
}
