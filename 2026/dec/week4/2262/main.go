package main

import (
	"fmt"
)

func appealSum(s string) int64 {
	last := [26]int{}
	for i := range last {
		last[i] = -1
	}

	result := int64(0)
	appeal := int64(0)
	for i, c := range s {
		index := c - 'a'
		appeal += int64(i - last[index])
		result += appeal
		last[index] = i
	}

	return result
}

func main() {
	// result: 28
	// s := "abbca"

	// result: 20
	s := "code"

	// result: 0
	// s := ""

	result := appealSum(s)
	fmt.Printf("result = %v\n", result)
}
