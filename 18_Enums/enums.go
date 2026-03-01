package main

// Topic: Enums (and enum-like patterns) in Go.
// Go does not have a built-in enum type. We simulate it with:
// - A custom type (e.g. OrderStatus int)
// - const block with iota (auto-incrementing)
// - iota resets to 0 in each const block
// - Use the type to restrict values and make code self-documenting

import "fmt"

type OrderStatus int

const (
	Received  OrderStatus = iota // 0
	Confirmed                    // 1
	Prepared                     // 2
	Delivered                    // 3
)

func changeOrderStatus(status OrderStatus) {
	fmt.Println("Changing order status to:", status)
}

func main() {
	// Step 1: Use the enum values.
	changeOrderStatus(Prepared)

	// Step 2: Compare and use in switch.
	status := Confirmed
	switch status {
	case Received:
		fmt.Println("Order received")
	case Confirmed:
		fmt.Println("Order confirmed")
	case Prepared:
		fmt.Println("Order prepared")
	case Delivered:
		fmt.Println("Order delivered")
	}
}
