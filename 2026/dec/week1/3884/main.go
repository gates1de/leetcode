package main

import (
	"fmt"
)

func firstMatchingIndex(s string) int {
	for i := range s {
		if s[i] == s[len(s)-i-1] {
			return i
		}
	}
	return -1
}

func main() {
	// result: 1
	// s := "abcacbd"

	// result: 1
	// s := "abc"

	// result: -1
	s := "abcdab"

	// result: 0
	// s := ""

	result := firstMatchingIndex(s)
	fmt.Printf("result = %v\n", result)
}
