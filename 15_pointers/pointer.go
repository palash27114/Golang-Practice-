package main

// Topic: Pointers in Go.
// Pointers hold the memory address of a value.
// - Use & to get the address of a variable
// - Use * to dereference (get the value at an address)
// - Passing a pointer lets a function modify the original variable
// - Go passes by value; without pointers, changes inside a function are lost

import "fmt"

// By value: receives a copy. Changes to num do not affect the caller.
func changeNumByValue(num int) {
	num = 5
	fmt.Println("Inside changeNumByValue:", num)
}

// By reference: receives a pointer. Changes to *num affect the original.
func changeNum(num *int) {
	fmt.Println("Inside changeNum, before:", *num)
	*num = 5
	fmt.Println("Inside changeNum, after:", *num)
}

func main() {
	num := 1

	// Step 1: Pass by value — original unchanged.
	changeNumByValue(num)
	fmt.Println("After by-value call:", num)

	// Step 2: Pass by reference — original is modified.
	changeNum(&num)
	fmt.Println("After by-reference call:", num)

	// Step 3: & gives the address; * dereferences.
	// fmt.Println("Memory address:", &num)
}
