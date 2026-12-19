package main

import (
	"fmt"
)

func findFarmland(land [][]int) [][]int {
	rows := len(land)
	if rows == 0 {
		return [][]int{}
	}
	cols := len(land[0])
	result := make([][]int, 0, rows)

	for row1, cells := range land {
		for col1, cell := range cells {
			if cell == 0 {
				continue
			}

			row2 := row1
			for row2 < rows && land[row2][col1] == 1 {
				row2++
			}
			col2 := col1
			for col2 < cols && land[row1][col2] == 1 {
				col2++
			}

			for r := row1; r < row2; r++ {
				for c := col1; c < col2; c++ {
					land[r][c] = 0
				}
			}
			result = append(result, []int{row1, col1, row2 - 1, col2 - 1})
		}
	}

	return result
}

func main() {
	// result: [[0,0,0,0],[1,1,2,2]]
	// land := [][]int{{1,0,0},{0,1,1},{0,1,1}}

	// result: [[0,0,1,1]]
	// land := [][]int{{1,1},{1,1}}

	// result: []
	land := [][]int{{0}}

	// result: []
	// land := [][]int{}

	result := findFarmland(land)
	fmt.Printf("result = %v\n", result)
}
