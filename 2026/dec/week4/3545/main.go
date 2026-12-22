package main

import (
	"fmt"
)

func minDeletion(s string, k int) int {
	counts := make([]int, 26)
	for _, c := range s {
		counts[c-'a']++
	}

	frequencies := make([]int, 0, 26)
	for _, count := range counts {
		if count > 0 {
			frequencies = append(frequencies, count)
		}
	}

	result := 0
	for len(frequencies) > k {
		minimumIndex := 0
		for i := 1; i < len(frequencies); i++ {
			if frequencies[i] < frequencies[minimumIndex] {
				minimumIndex = i
			}
		}
		result += frequencies[minimumIndex]
		frequencies[minimumIndex] = frequencies[len(frequencies)-1]
		frequencies = frequencies[:len(frequencies)-1]
	}

	return result
}

func main() {
	// result: 1
	// s := "abc"
	// k := 2

	// result: 0
	// s := "aabb"
	// k := 2

	// result: 2
	s := "yyyzz"
	k := 1

	// result: 0
	// s := ""
	// k := 0

	result := minDeletion(s, k)
	fmt.Printf("result = %v\n", result)
}
