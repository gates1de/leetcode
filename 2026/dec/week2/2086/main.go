package main

import (
	"fmt"
)

func minimumBuckets(hamsters string) int {
	grid := []byte(hamsters)
	result := 0
	for i, cell := range grid {
		if cell != 'H' {
			continue
		}
		if i > 0 && grid[i-1] == 'B' {
			continue
		}
		if i+1 < len(grid) && grid[i+1] == '.' {
			grid[i+1] = 'B'
			result++
			continue
		}
		if i > 0 && grid[i-1] == '.' {
			grid[i-1] = 'B'
			result++
			continue
		}
		return -1
	}
	return result
}

func main() {
	// result: 2
	// hamsters := "H..H"

	// result: 1
	// hamsters := ".H.H."

	// result: -1
	hamsters := ".HHH."

	// result: 0
	// hamsters := ""

	result := minimumBuckets(hamsters)
	fmt.Printf("result = %v\n", result)
}
