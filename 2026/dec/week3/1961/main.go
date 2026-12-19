package main

import (
	"fmt"
)

func isPrefixString(s string, words []string) bool {
	position := 0
	for _, word := range words {
		if position+len(word) > len(s) || s[position:position+len(word)] != word {
			return false
		}
		position += len(word)
		if position == len(s) {
			return true
		}
	}
	return false
}

func main() {
	// result: true
	// s := "iloveleetcode"
	// words := []string{"i","love","leetcode","apples"}

	// result: false
	s := "iloveleetcode"
	words := []string{"apples", "i", "love", "leetcode"}

	// result: true
	// s := ""
	// words := []string{}

	result := isPrefixString(s, words)
	fmt.Printf("result = %v\n", result)
}
