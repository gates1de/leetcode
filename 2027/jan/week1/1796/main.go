package main

import (
	"fmt"
)

func secondHighest(s string) int {
	first := -1
	second := -1
	for _, c := range s {
		if c < '0' || c > '9' {
			continue
		}

		digit := int(c - '0')
		if digit > first {
			second = first
			first = digit
		} else if digit < first && digit > second {
			second = digit
		}
	}

	return second
}

func main() {
	// result: 2
	// s := "dfa12321afd"

	// result: -1
	s := "abc1111"

	// result: 0
	// s := ""

	result := secondHighest(s)
	fmt.Printf("result = %v\n", result)
}
