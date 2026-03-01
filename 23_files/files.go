package main

// Topic: File I/O in Go.
// The os package provides file operations. Common patterns:
// - os.Create / os.Open for writing and reading
// - os.ReadFile reads entire file into []byte
// - bufio for buffered/streaming reads and writes
// - Always check errors; use defer to close files
// - os.Remove deletes a file

import (
	"fmt"
	"os"
)

func main() {
	// Step 1: Create a file and write to it.
	create, err := os.Create("example.txt")
	if err != nil {
		panic(err)
	}
	defer create.Close()
	create.WriteString("Hello from Go!\n")
	fmt.Println("Created example.txt")

	// Step 2: Read entire file with os.ReadFile.
	data, err := os.ReadFile("example.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println("Contents:", string(data))

	// Step 3: List directory contents.
	dir, err := os.Open(".")
	if err != nil {
		panic(err)
	}
	defer dir.Close()
	entries, err := dir.ReadDir(-1)
	if err != nil {
		panic(err)
	}
	fmt.Println("Files in current directory:")
	for _, e := range entries {
		fmt.Println("  ", e.Name(), "(dir:", e.IsDir(), ")")
	}

	// Step 4: Delete the file we created (optional — comment out to keep it).
	// err = os.Remove("example.txt")
	// if err != nil {
	// 	panic(err)
	// }
	// fmt.Println("Deleted example.txt")
}
