package main

import (
	"fmt"
)

func maxProduct(nums []int) int64 {
	maxValue, secondValue := int64(0), int64(0)
	for _, num := range nums {
		value := int64(num)
		if value < 0 {
			value = -value
		}
		if value >= maxValue {
			secondValue = maxValue
			maxValue = value
		} else if value > secondValue {
			secondValue = value
		}
	}
	return maxValue * secondValue * 100000
}

func main() {
	// result: 3500000
	// nums := []int{-5,7,0}

	// result: 1200000
	nums := []int{-4, -2, -1, -3}

	// result: 0
	// nums := []int{0,10,0}

	// result: 0
	// nums := []int{}

	result := maxProduct(nums)
	fmt.Printf("result = %v\n", result)
}
