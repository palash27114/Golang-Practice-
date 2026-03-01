package main

// Topic: Variadic functions in Go.
// A variadic function accepts zero or more arguments of a variable type.
// - Use ... before the type name: nums ...int
// - Inside the function, nums is a slice of that type
// - To pass a slice: use the spread operator: sum(mySlice...)

import "fmt"

// sum adds all integers. nums is a slice of int.
func sum(nums ...int) int {
	total := 0
	for _, num := range nums {
		total += num
	}
	return total
}

func main() {
	// Step 1: Pass multiple arguments directly.
	k := sum(3, 4, 5, 6)
	fmt.Println(k)

	// Step 2: Pass a slice using the spread operator (...).
	nums := []int{3, 4, 5, 6}
	k2 := sum(nums...)
	fmt.Println(k2)
}
