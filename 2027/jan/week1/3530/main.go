package main

import (
	"fmt"
)

func maxProfit(n int, edges [][]int, score []int) int {
	predecessors := make([]int, n)
	for _, edge := range edges {
		predecessors[edge[1]] |= 1 << edge[0]
	}

	full := (1 << n) - 1
	dp := make([]int, 1<<n)
	for i := range dp {
		dp[i] = -1
	}
	dp[0] = 0

	for mask := 0; mask <= full; mask++ {
		if dp[mask] < 0 {
			continue
		}

		position := 1
		for bits := mask; bits > 0; bits &= bits - 1 {
			position++
		}

		for node := 0; node < n; node++ {
			bit := 1 << node
			if mask&bit != 0 || predecessors[node]&mask != predecessors[node] {
				continue
			}

			next := mask | bit
			profit := dp[mask] + score[node]*position
			if profit > dp[next] {
				dp[next] = profit
			}
		}
	}

	return dp[full]
}

func main() {
	// result: 8
	// n := 2
	// edges := [][]int{{0, 1}}
	// score := []int{2, 3}

	// result: 25
	n := 3
	edges := [][]int{{0, 1}, {0, 2}}
	score := []int{1, 6, 3}

	// result: 0
	// n := 0
	// edges := [][]int{}
	// score := []int{}

	result := maxProfit(n, edges, score)
	fmt.Printf("result = %v\n", result)
}
