package main

import (
	"fmt"
)

func canMakeSubsequence(s string, t string) bool {
	matched := 0
	replaced := 0
	for _, char := range t {
		previousMatched := matched
		if matched < len(s) && s[matched] == byte(char) {
			matched++
		}
		if replaced < len(s) && s[replaced] == byte(char) {
			replaced++
		}
		if previousMatched < len(s) && replaced < previousMatched+1 {
			replaced = previousMatched + 1
		}
	}
	return replaced == len(s)
}

func main() {
	// result: true
	// s := "cat"
	// t := "chat"

	// result: false
	s := "plane"
	t := "apple"

	// result: false
	// s := ""
	// t := ""

	result := canMakeSubsequence(s, t)
	fmt.Printf("result = %v\n", result)
}
