package main

import (
	"fmt"
)

func minLights(lights []int) int {
	n := len(lights)
	starts := make([]int, n)
	for i := range starts {
		starts[i] = -1
	}

	for i, light := range lights {
		if light == 0 {
			continue
		}
		left := max(0, i-light)
		right := min(n-1, i+light)
		starts[left] = max(starts[left], right)
	}

	result := 0
	coveredRight := -1
	for i := range lights {
		coveredRight = max(coveredRight, starts[i])
		if i > coveredRight {
			result++
			coveredRight = min(n-1, i+2)
		}
	}

	return result
}

func main() {
	// result: 2
	// lights := []int{0, 0, 0, 0}

	// result: 1
	lights := []int{0, 0, 0, 2, 0}

	// result: 0
	// lights := []int{}

	result := minLights(lights)
	fmt.Printf("result = %v\n", result)
}
