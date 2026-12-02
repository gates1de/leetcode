package main

import (
	"fmt"
)

func smallestStringWithSwaps(s string, pairs [][]int) string {
	parent := make([]int, len(s))
	head := make([]int, len(s))
	next := make([]int, len(s))
	for i := range parent {
		parent[i] = -1
		head[i] = -1
	}

	var find func(int) int
	find = func(x int) int {
		if parent[x] >= 0 {
			parent[x] = find(parent[x])
			return parent[x]
		}
		return x
	}

	for _, pair := range pairs {
		x := find(pair[0])
		y := find(pair[1])
		if x == y {
			continue
		}
		if parent[x] > parent[y] {
			x, y = y, x
		}
		parent[x] += parent[y]
		parent[y] = x
	}

	for i := len(s) - 1; i >= 0; i-- {
		root := find(i)
		next[i] = head[root]
		head[root] = i
	}

	result := []byte(s)
	for _, start := range head {
		if start == -1 {
			continue
		}
		counts := [26]int{}
		for i := start; i != -1; i = next[i] {
			counts[s[i]-'a']++
		}
		for ch := byte('a'); ch <= 'z'; ch++ {
			for counts[ch-'a'] > 0 {
				result[start] = ch
				start = next[start]
				counts[ch-'a']--
			}
		}
	}

	return string(result)
}

func main() {
	// result: "bacd"
	// s := "dcab"
	// pairs := [][]int{{0, 3}, {1, 2}}

	// result: "abcd"
	// s := "dcab"
	// pairs := [][]int{{0, 3}, {1, 2}, {0, 2}}

	// result: "abc"
	s := "cba"
	pairs := [][]int{{0, 1}, {1, 2}}

	// result:
	// s := ""
	// pairs := [][]int{}

	result := smallestStringWithSwaps(s, pairs)
	fmt.Printf("result = %v\n", result)
}
