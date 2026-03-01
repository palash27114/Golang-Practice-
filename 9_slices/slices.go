package main

// Topic: Slices in Go.
// Slices are dynamic, resizable views over arrays — like ArrayList in Java.
// Key points:
// - Uninitialized slice is nil (no underlying array yet)
// - Use make() to pre-allocate with length and optional capacity
// - append() adds elements and may reallocate (capacity often doubles)
// - Slices share memory: modifying a slice can affect others that share the same backing array

import (
	"fmt"
	"slices"
)

func main() {
	// Step 1: Uninitialized slice is nil.
	var num []int
	fmt.Println("Is nil?", num == nil)
	fmt.Println("Length:", len(num))

	// Step 2: make(slice, length, capacity) — pre-allocate with room to grow.
	// length=2 means two zero elements; capacity=5 means space for 5 before reallocation.
	var nums = make([]int, 2, 5)
	nums = append(nums, 1)
	nums = append(nums, 2)
	nums = append(nums, 3)
	nums = append(nums, 4)

	fmt.Println(nums)
	fmt.Println("Capacity after appends:", cap(nums))

	// Step 3: Slice literal — create with initial values.
	// nums := []int{1, 2, 3}

	// Step 4: Slice operator [start:end] — like Python, end is exclusive.
	// nd := []int{1, 2, 3}
	// fmt.Println(nd[0:2]) // [1, 2]

	// Step 5: Compare slices with slices.Equal (from standard library).
	var nums1 = []int{1, 2}
	var nums2 = []int{1, 2}
	fmt.Println("Slices equal?", slices.Equal(nums1, nums2))

	// Step 6: 2D slice (slice of slices).
	var nu = [][]int{{1, 3}, {2, 3}}
	fmt.Println(nu)
}
