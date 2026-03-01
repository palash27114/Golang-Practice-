package main

// Topic: Structs in Go.
// Structs are custom types that group related fields together.
// Key points:
// - Uninitialized fields get zero values (0, "", false, nil)
// - Structs can be embedded (composition) — fields are "promoted"
// - Anonymous structs: struct{...}{...} for one-off data
// - Methods can be defined on structs with (receiver) syntax

import (
	"fmt"
	"time"
)

// order embeds fields for an order. Zero values: id="", amount=0, status=false, createdAt=zero time.
type order struct {
	id        string
	amount    float32
	status    bool
	createdAt time.Time
}

// customer embeds order — customer has all order fields "promoted" (e.g. customer.id, customer.amount).
type customer struct {
	name  string
	phone string
	order
}

func main() {
	// Step 1: Create an order with field values.
	oldOrder := order{
		id:     "1",
		amount: 50.00,
		status: true,
	}
	fmt.Println(oldOrder)

	// Step 2: Create a customer with embedded order.
	newOrder := customer{
		name:  "hello",
		phone: "555-1234",
		order: oldOrder,
	}
	fmt.Println(newOrder)

	// Step 3: Access embedded fields (promoted).
	fmt.Println(newOrder.amount, newOrder.id)

	// Step 4: Anonymous struct — no named type, useful for one-off data.
	language := struct {
		name   string
		isGood bool
	}{"golang", true}
	fmt.Println(language)
}
