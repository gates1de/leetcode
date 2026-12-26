package main

import (
	"fmt"
)

func subArrayRanges(nums []int) int64 {
	n := len(nums)
	if n == 0 {
		return 0
	}

	left := make([]int, n)
	stack := make([]int, 0, n)
	result := int64(0)

	for i, num := range nums {
		for len(stack) > 0 && nums[stack[len(stack)-1]] <= num {
			stack = stack[:len(stack)-1]
		}
		if len(stack) > 0 {
			left[i] = stack[len(stack)-1] + 1
		}
		stack = append(stack, i)
	}

	stack = stack[:0]
	for i := n - 1; i >= 0; i-- {
		for len(stack) > 0 && nums[stack[len(stack)-1]] < nums[i] {
			stack = stack[:len(stack)-1]
		}
		right := n
		if len(stack) > 0 {
			right = stack[len(stack)-1]
		}
		result += int64(nums[i]) * int64(i-left[i]+1) * int64(right-i)
		stack = append(stack, i)
	}

	stack = stack[:0]
	for i, num := range nums {
		for len(stack) > 0 && nums[stack[len(stack)-1]] >= num {
			stack = stack[:len(stack)-1]
		}
		left[i] = 0
		if len(stack) > 0 {
			left[i] = stack[len(stack)-1] + 1
		}
		stack = append(stack, i)
	}

	stack = stack[:0]
	for i := n - 1; i >= 0; i-- {
		for len(stack) > 0 && nums[stack[len(stack)-1]] > nums[i] {
			stack = stack[:len(stack)-1]
		}
		right := n
		if len(stack) > 0 {
			right = stack[len(stack)-1]
		}
		result -= int64(nums[i]) * int64(i-left[i]+1) * int64(right-i)
		stack = append(stack, i)
	}

	return result
}

func main() {
	// result: 4
	// nums := []int{1,2,3}

	// result: 4
	// nums := []int{1,3,3}

	// result: 59
	nums := []int{4, -2, -3, 4, 1}

	// result: 0
	// nums := []int{}

	result := subArrayRanges(nums)
	fmt.Printf("result = %v\n", result)
}
