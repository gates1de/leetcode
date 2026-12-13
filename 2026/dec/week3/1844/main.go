package main

import (
	"fmt"
)

func replaceDigits(s string) string {
	result := []byte(s)
	for i := 1; i < len(result); i += 2 {
		result[i] = result[i-1] + result[i] - '0'
	}
	return string(result)
}

func main() {
	// result: "abcdef"
	// s := "a1c1e1"

	// result: "abbdcfdhe"
	s := "a1b2c3d4e"

	// result: ""
	// s := ""

	result := replaceDigits(s)
	fmt.Printf("result = %v\n", result)
}
