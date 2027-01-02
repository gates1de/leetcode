package main

import (
	"fmt"
)

var badVersion int

func isBadVersion(version int) bool {
	return version >= badVersion
}

func firstBadVersion(n int) int {
	left := 1
	right := n
	for left < right {
		middle := left + (right-left)/2
		if isBadVersion(middle) {
			right = middle
		} else {
			left = middle + 1
		}
	}

	return left
}

func main() {
	// result: 4
	// n := 5
	// badVersion = 4

	// result: 1
	n := 1
	badVersion = 1

	// result: 0
	// n := 0

	result := firstBadVersion(n)
	fmt.Printf("result = %v\n", result)
}
