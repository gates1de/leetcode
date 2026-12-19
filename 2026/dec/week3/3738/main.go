package main

import (
	"fmt"
)

func longestSubarray(nums []int) int {
	n := len(nums)
	if n == 0 {
		return 0
	}

	left := make([]int, n)
	left[0] = 1
	result := 1
	for i := 1; i < n; i++ {
		left[i] = 1
		if nums[i-1] <= nums[i] {
			left[i] = left[i-1] + 1
		}
		if left[i] > result {
			result = left[i]
		}
	}

	right := make([]int, n)
	right[n-1] = 1
	for i := n - 2; i >= 0; i-- {
		right[i] = 1
		if nums[i] <= nums[i+1] {
			right[i] = right[i+1] + 1
		}
	}

	for i := range nums {
		candidate := 1
		if i > 0 {
			candidate += left[i-1]
		}
		if i+1 < n {
			if i == 0 || nums[i-1] <= nums[i+1] {
				candidate += right[i+1]
			} else if right[i+1]+1 > candidate {
				candidate = right[i+1] + 1
			}
		}
		if candidate > result {
			result = candidate
		}
	}
	return result
}

func main() {
	// result: 4
	// nums := []int{1,2,3,1,2}

	// result: 5
	nums := []int{2, 2, 2, 2, 2}

	// result: 0
	// nums := []int{}

	result := longestSubarray(nums)
	fmt.Printf("result = %v\n", result)
}
