package main

import (
	"fmt"
)

func toggleLightBulbs(bulbs []int) []int {
	state := make([]bool, 101)
	for _, bulb := range bulbs {
		state[bulb] = !state[bulb]
	}

	result := make([]int, 0)
	for bulb := 1; bulb <= 100; bulb++ {
		if state[bulb] {
			result = append(result, bulb)
		}
	}
	return result
}

func main() {
	// result: [20 30]
	// bulbs := []int{10, 30, 20, 10}

	// result: []
	bulbs := []int{100, 100}

	// result: []
	// bulbs := []int{}

	result := toggleLightBulbs(bulbs)
	fmt.Printf("result = %v\n", result)
}

