package main

import (
	"fmt"
)

func matchReplacement(s string, sub string, mappings [][]byte) bool {
	if len(sub) == 0 || len(sub) > len(s) {
		return false
	}

	allowed := [128][128]bool{}
	for _, mapping := range mappings {
		allowed[mapping[0]][mapping[1]] = true
	}

	for i := 0; i+len(sub) <= len(s); i++ {
		matched := true
		for j := range sub {
			if s[i+j] != sub[j] && !allowed[sub[j]][s[i+j]] {
				matched = false
				break
			}
		}
		if matched {
			return true
		}
	}
	return false
}

func main() {
	// result: true
	// s := "fool3e7bar"
	// sub := "leet"
	// mappings := [][]byte{{'e','3'},{'t','7'},{'t','8'}}

	// result: false
	// s := "fooleetbar"
	// sub := "f00l"
	// mappings := [][]byte{{'o','0'}}

	// result: true
	s := "Fool33tbaR"
	sub := "leetd"
	mappings := [][]byte{{'e', '3'}, {'t', '7'}, {'t', '8'}, {'d', 'b'}, {'p', 'b'}}

	// result: false
	// s := ""
	// sub := ""
	// mappings := [][]byte{}

	result := matchReplacement(s, sub, mappings)
	fmt.Printf("result = %v\n", result)
}
