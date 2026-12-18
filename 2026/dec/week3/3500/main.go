package main

import (
	"fmt"
)

func minimumCost(nums []int, cost []int, k int) int64 {
	n := len(nums)
	prefixNums := make([]int64, n+1)
	prefixCost := make([]int64, n+1)
	for i := range nums {
		prefixNums[i+1] = prefixNums[i] + int64(nums[i])
		prefixCost[i+1] = prefixCost[i] + int64(cost[i])
	}

	const inf int64 = 1 << 62
	dpPrev := make([]int64, n+1)
	dpNext := make([]int64, n+1)
	for i := range dpPrev {
		dpPrev[i] = inf
		dpNext[i] = inf
	}
	dpPrev[0] = 0

	tree := make([]line, 4*(n+1))
	xs := make([]int64, n+1)
	result := inf
	for groups := 1; groups <= n; groups++ {
		for i := range dpNext {
			dpNext[i] = inf
		}
		for i := range tree {
			tree[i] = line{intercept: inf}
		}

		shift := int64(k) * int64(groups)
		for i := range xs {
			xs[i] = prefixNums[i] + shift
		}

		for end := groups; end <= n; end++ {
			start := end - 1
			if dpPrev[start] != inf {
				addLine(tree, 1, 0, n, xs, line{
					slope:     -prefixCost[start],
					intercept: dpPrev[start],
				}, inf)
			}

			best := queryLine(tree, 1, 0, n, end, xs, inf)
			dpNext[end] = xs[end]*prefixCost[end] + best
		}

		if dpNext[n] < result {
			result = dpNext[n]
		}
		dpPrev, dpNext = dpNext, dpPrev
	}
	return result
}

type line struct {
	slope     int64
	intercept int64
}

func lineValue(current line, x int64, inf int64) int64 {
	if current.intercept == inf {
		return inf
	}
	return current.slope*x + current.intercept
}

func addLine(tree []line, node, left, right int, xs []int64, current line, inf int64) {
	if tree[node].intercept == inf {
		tree[node] = current
		return
	}

	middle := (left + right) / 2
	if lineValue(current, xs[middle], inf) < lineValue(tree[node], xs[middle], inf) {
		tree[node], current = current, tree[node]
	}
	if left == right {
		return
	}

	if lineValue(current, xs[left], inf) < lineValue(tree[node], xs[left], inf) {
		addLine(tree, node*2, left, middle, xs, current, inf)
	} else if lineValue(current, xs[right], inf) < lineValue(tree[node], xs[right], inf) {
		addLine(tree, node*2+1, middle+1, right, xs, current, inf)
	}
}

func queryLine(tree []line, node, left, right, index int, xs []int64, inf int64) int64 {
	result := lineValue(tree[node], xs[index], inf)
	if left == right {
		return result
	}

	middle := (left + right) / 2
	if index <= middle {
		value := queryLine(tree, node*2, left, middle, index, xs, inf)
		if value < result {
			result = value
		}
	} else {
		value := queryLine(tree, node*2+1, middle+1, right, index, xs, inf)
		if value < result {
			result = value
		}
	}
	return result
}

func main() {
	// result: 110
	// nums := []int{3,1,4}
	// cost := []int{4,6,6}
	// k := 1

	// result: 985
	nums := []int{4, 8, 5, 1, 14, 2, 2, 12, 1}
	cost := []int{7, 2, 8, 4, 2, 2, 1, 1, 2}
	k := 7

	// result: 0
	// nums := []int{}
	// cost := []int{}
	// k := 0

	result := minimumCost(nums, cost, k)
	fmt.Printf("result = %v\n", result)
}
