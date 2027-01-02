package main

import (
	"fmt"
	"math/bits"
)

func maxProfit(n int, edges [][]int, score []int) int {
	predecessors := make([]int, n)
	for _, edge := range edges {
		predecessors[edge[1]] |= 1 << edge[0]
	}

	full := (1 << n) - 1
	dp := make([]int32, 1<<n)
	for i := range dp {
		dp[i] = -1
	}
	dp[0] = 0

	for mask := 0; mask <= full; mask++ {
		if dp[mask] < 0 {
			continue
		}

		position := bits.OnesCount(uint(mask)) + 1

		available := full ^ mask
		for available != 0 {
			bit := available & -available
			available ^= bit
			node := bits.TrailingZeros(uint(bit))
			if predecessors[node]&mask != predecessors[node] {
				continue
			}

			next := mask | bit
			profit := dp[mask] + int32(score[node]*position)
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
