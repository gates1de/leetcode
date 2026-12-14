package main

import (
	"fmt"
)

func countPyramids(grid [][]int) int {
	m, n := len(grid), len(grid[0])
	count := func(start, end, step int) int {
		next := make([]int, n)
		current := make([]int, n)
		result := 0

		for r := start; r != end; r += step {
			adjacent := r - step
			for c, cell := range grid[r] {
				if cell == 0 {
					current[c] = 0
					continue
				}

				height := 1
				if adjacent >= 0 && adjacent < m && c > 0 && c+1 < n {
					height = next[c-1]
					if next[c] < height {
						height = next[c]
					}
					if next[c+1] < height {
						height = next[c+1]
					}
					height++
				}
				current[c] = height
				result += height - 1
			}
			current, next = next, current
		}
		return result
	}

	return count(m-1, -1, -1) + count(0, m, 1)
}

func main() {
	// result: 2
	// grid := [][]int{{0,1,1,0},{1,1,1,1}}

	// result: 2
	// grid := [][]int{{1,1,1},{1,1,1}}

	// result: 13
	grid := [][]int{{1, 1, 1, 1, 0}, {1, 1, 1, 1, 1}, {1, 1, 1, 1, 1}, {0, 1, 0, 0, 1}}

	// result: 0
	// grid := [][]int{}

	result := countPyramids(grid)
	fmt.Printf("result = %v\n", result)
}
