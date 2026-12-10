package main

import (
	"fmt"
)

func arrayChange(nums []int, operations [][]int) []int {
	index := make(map[int]int, len(nums))
	for i, num := range nums {
		index[num] = i
	}

	for _, operation := range operations {
		old, new := operation[0], operation[1]
		position := index[old]
		nums[position] = new
		delete(index, old)
		index[new] = position
	}
	return nums
}

func main() {
	// result: [3,2,7,1]
	// nums := []int{1,2,4,6}
	// operations := [][]int{{1,3},{4,7},{6,1}}

	// result: [2,1]
	nums := []int{1, 2}
	operations := [][]int{{1, 3}, {2, 1}, {3, 2}}

	// result: []
	// nums := []int{}
	// operations := [][]int{}

	result := arrayChange(nums, operations)
	fmt.Printf("result = %v\n", result)
}
