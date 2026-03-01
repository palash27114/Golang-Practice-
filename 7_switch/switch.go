package main

// Topic: Switch statements in Go.
// Go's switch is more flexible than in many languages:
// - Value switch: match against specific values
// - Multiple conditions in one case (comma-separated)
// - Type switch: determine the type of an interface{} value
// - No need to "break" — cases don't fall through by default

import (
	"fmt"
	"time"
)

func main() {
	// Step 1: Basic value switch.
	i := 2
	switch i {
	case 1:
		fmt.Println("one")
	case 2:
		fmt.Println("two")
	case 3:
		fmt.Println("three")
	default:
		fmt.Println("other")
	}

	// Step 2: Multiple conditions in one case (comma-separated).
	switch time.Now().Weekday() {
	case time.Saturday, time.Sunday:
		fmt.Println("It's weekend")
	default:
		fmt.Println("It's workday")
	}

	// Step 3: Type switch — discover the type of an interface{} value.
	whoAmI := func(i interface{}) {
		switch t := i.(type) {
		case int:
			fmt.Println("It's int")
		case string:
			fmt.Println("It's string")
		case bool:
			fmt.Println("It's bool")
		default:
			fmt.Println("Other type:", t)
		}
	}

	whoAmI(42)
	whoAmI("golang")
	whoAmI(true)
	whoAmI(55.6)
}
