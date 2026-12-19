package main

import (
	"fmt"
)

func longestArithmetic(nums []int) int {
	n := len(nums)
	if n <= 2 {
		return n
	}

	left := make([]int, n)
	left[0] = 1
	left[1] = 2
	for i := 2; i < n; i++ {
		left[i] = 2
		if nums[i]-nums[i-1] == nums[i-1]-nums[i-2] {
			left[i] = left[i-1] + 1
		}
	}

	right := make([]int, n)
	right[n-1] = 1
	right[n-2] = 2
	for i := n - 3; i >= 0; i-- {
		right[i] = 2
		if nums[i+1]-nums[i] == nums[i+2]-nums[i+1] {
			right[i] = right[i+1] + 1
		}
	}

	result := 1
	for i := range nums {
		leftLength := 0
		if i > 0 {
			leftLength = left[i-1]
		}
		rightLength := 0
		if i+1 < n {
			rightLength = right[i+1]
		}

		candidate := leftLength
		if rightLength > candidate {
			candidate = rightLength
		}
		candidate++

		if leftLength > 0 && rightLength > 0 {
			hasLeftDifference := i >= 2
			hasRightDifference := i+2 < n
			leftValue := int64(nums[i-1])
			rightValue := int64(nums[i+1])
			canBridge := func(difference int64) bool {
				return leftValue+difference == rightValue-difference
			}

			if hasLeftDifference {
				difference := int64(nums[i-1]) - int64(nums[i-2])
				if canBridge(difference) && leftLength+2 > candidate {
					candidate = leftLength + 2
				}
			}
			if hasRightDifference {
				difference := int64(nums[i+2]) - int64(nums[i+1])
				if canBridge(difference) && rightLength+2 > candidate {
					candidate = rightLength + 2
				}
			}
			if hasLeftDifference && hasRightDifference {
				leftDifference := int64(nums[i-1]) - int64(nums[i-2])
				rightDifference := int64(nums[i+2]) - int64(nums[i+1])
				if leftDifference == rightDifference && canBridge(leftDifference) {
					candidate = leftLength + rightLength + 1
				}
			} else if !hasLeftDifference && !hasRightDifference && (rightValue-leftValue)%2 == 0 {
				candidate = leftLength + rightLength + 1
			}
		}
		if candidate > result {
			result = candidate
		}
	}
	return result
}

func main() {
	// result: 5
	// nums := []int{9,7,5,10,1}

	// result: 3
	// nums := []int{1,2,6,7}

	// result: 4
	nums := []int{79734, 13414, 52866, 11223, 46264, 42963}

	// result: 0
	// nums := []int{}

	result := longestArithmetic(nums)
	fmt.Printf("result = %v\n", result)
}
