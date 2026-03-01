package main

// Topic: Interfaces in Go.
// Interfaces define behavior: a set of method signatures.
// Key points:
// - Any type that implements all methods satisfies the interface (implicit, no "implements" keyword)
// - Enables polymorphism and dependency injection
// - "Open-closed" principle: add new implementations without changing existing code
// - Empty interface{} can hold any type (use sparingly; generics often better)

import "fmt"

// payer defines the behavior for payment gateways.
type payer interface {
	pay(amount float32)
}

// payment holds a payer and delegates to it — we can swap implementations.
type payment struct {
	gateway payer
}

func (p payment) makePayment(amount float32) {
	p.gateway.pay(amount)
}

// razor implements payer.
type razor struct{}

func (r razor) pay(amount float32) {
	fmt.Println("Payment via Razor:", amount)
}

// stripe implements payer.
type stripe struct{}

func (s stripe) pay(amount float32) {
	fmt.Println("Payment via Stripe:", amount)
}

// fakePayment implements payer (for testing).
type fakePayment struct{}

func (f fakePayment) pay(amount float32) {
	fmt.Println("Fake gateway (testing):", amount)
}

func main() {
	// Step 1: Use Razor as the payment gateway.
	razorGateway := razor{}
	paid := payment{gateway: razorGateway}
	paid.makePayment(100)

	// Step 2: Swap to Stripe — same code, different behavior.
	stripeGateway := stripe{}
	paid2 := payment{gateway: stripeGateway}
	paid2.makePayment(50)

	// Step 3: Use fake gateway for tests.
	fake := fakePayment{}
	paid3 := payment{gateway: fake}
	paid3.makePayment(0)
}
