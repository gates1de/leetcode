package main

import (
	"fmt"
)

func friendRequests(n int, restrictions [][]int, requests [][]int) []bool {
	parent := make([]int, n)
	for i := range parent {
		parent[i] = i
	}

	var find func(int) int
	find = func(x int) int {
		if parent[x] != x {
			parent[x] = find(parent[x])
		}
		return parent[x]
	}

	result := make([]bool, len(requests))
	for i, request := range requests {
		x := find(request[0])
		y := find(request[1])
		if x == y {
			result[i] = true
			continue
		}

		possible := true
		for _, restriction := range restrictions {
			if (find(restriction[0]) == x && find(restriction[1]) == y) ||
				(find(restriction[0]) == y && find(restriction[1]) == x) {
				possible = false
				break
			}
		}
		if !possible {
			continue
		}

		parent[y] = x
		result[i] = true
	}

	return result
}

func main() {
	// result: [true,false]
	// n := 3
	// restrictions := [][]int{{0,1}}
	// requests := [][]int{{0,2}{2,1}}

	// result: [true,false]
	// n := 3
	// restrictions := [][]int{{0,1}}
	// requests := [][]int{{1,2}{0,2}}

	// result: [true,false,true,false]
	n := 5
	restrictions := [][]int{{0, 1}, {1, 2}, {2, 3}}
	requests := [][]int{{0, 4}, {1, 2}, {3, 1}, {3, 4}}

	// result: []
	// n := 0
	// restrictions := [][]int{}
	// requests := [][]int{}

	result := friendRequests(n, restrictions, requests)
	fmt.Printf("result = %v\n", result)
}
