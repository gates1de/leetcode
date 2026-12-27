package main

import (
	"fmt"
)

func trafficSignal(timer int) string {
	if timer == 0 {
		return "Green"
	}
	if timer == 30 {
		return "Orange"
	}
	if timer > 30 && timer <= 90 {
		return "Red"
	}
	return "Invalid"
}

func main() {
	// result: Red
	// timer := 60

	// result: Invalid
	timer := 5

	// result: ""
	// timer := 0

	result := trafficSignal(timer)
	fmt.Printf("result = %v\n", result)
}

