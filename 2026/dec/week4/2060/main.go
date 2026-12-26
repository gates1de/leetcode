package main

import (
	"fmt"
)

func possiblyEquals(s1 string, s2 string) bool {
	type state struct {
		i, j, diff int
	}

	seen := make(map[state]bool)
	memo := make(map[state]bool)
	var dfs func(i, j, diff int) bool
	isDigit := func(c byte) bool {
		return c >= '1' && c <= '9'
	}

	dfs = func(i, j, diff int) bool {
		current := state{i, j, diff}
		if seen[current] {
			return memo[current]
		}
		seen[current] = true

		if i == len(s1) && j == len(s2) {
			memo[current] = diff == 0
			return memo[current]
		}

		if i < len(s1) && isDigit(s1[i]) {
			number := 0
			for k := i; k < len(s1) && k < i+3 && isDigit(s1[k]); k++ {
				number = number*10 + int(s1[k]-'0')
				if dfs(k+1, j, diff+number) {
					memo[current] = true
					return true
				}
			}
		}

		if j < len(s2) && isDigit(s2[j]) {
			number := 0
			for k := j; k < len(s2) && k < j+3 && isDigit(s2[k]); k++ {
				number = number*10 + int(s2[k]-'0')
				if dfs(i, k+1, diff-number) {
					memo[current] = true
					return true
				}
			}
		}

		if diff > 0 {
			if j < len(s2) && !isDigit(s2[j]) {
				memo[current] = dfs(i, j+1, diff-1)
			}
		} else if diff < 0 {
			if i < len(s1) && !isDigit(s1[i]) {
				memo[current] = dfs(i+1, j, diff+1)
			}
		} else if i < len(s1) && j < len(s2) && !isDigit(s1[i]) && !isDigit(s2[j]) && s1[i] == s2[j] {
			memo[current] = dfs(i+1, j+1, 0)
		}

		return memo[current]
	}

	return dfs(0, 0, 0)
}

func main() {
	// result: true
	// s1 := "internationalization"
	// s2 := "i18n"

	// result: true
	// s1 := "l123e"
	// s2 := "44"

	// result: false
	s1 := "a5b"
	s2 := "c5b"

	// result: false
	// s1 := ""
	// s2 := ""

	result := possiblyEquals(s1, s2)
	fmt.Printf("result = %v\n", result)
}
