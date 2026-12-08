package main

import (
	"fmt"
)

func minimumAverageDifference(nums []int) int {
	n := len(nums)
	if n == 0 {
		return 0
	}

	sum := int64(0)
	for _, num := range nums {
		sum += int64(num)
	}

	minDiff := int64(1<<63 - 1)
	leftSum := int64(0)
	rightSum := sum
	result := int(0)
	for i, num := range nums {
		leftSum += int64(num)
		rightSum -= int64(num)
		numOfLeftNums := i + 1
		numOfRightNums := n - i - 1

		leftAverage := leftSum / int64(numOfLeftNums)
		rightAverage := int64(0)
		if numOfRightNums > 0 {
			rightAverage = rightSum / int64(numOfRightNums)
		}
		diff := abs(leftAverage, rightAverage)

		if diff < minDiff {
			minDiff = diff
			result = i
		}
	}
	return result
}

func abs(a, b int64) int64 {
	if b > a {
		return b - a
	}
	return a - b
}

func main() {
	// result: 3
	// nums := []int{2,5,3,9,5,3}

	// result: 0
	// nums := []int{0}

	// result: 0
	// nums := []int{9,9,9,9,9,9,9,9,8}

	// result: 0
	// nums := []int{0,0,0,0,0}

	// result: 0
	nums := []int{0, 1, 0, 1, 0, 1}

	// result:
	// nums := []int{}

	result := minimumAverageDifference(nums)
	fmt.Printf("result = %v\n", result)
}
