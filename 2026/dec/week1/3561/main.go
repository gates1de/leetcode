package main

import (
	"container/heap"
	"fmt"
)

func resultingString(s string) string {
	n := len(s)
	prev := make([]int, n)
	next := make([]int, n)
	for i := range s {
		prev[i] = i - 1
		next[i] = i + 1
	}
	if n > 0 {
		next[n-1] = -1
	}

	consecutive := func(x, y byte) bool {
		diff := int(x) - int(y)
		return diff == 1 || diff == -1 || diff == 25 || diff == -25
	}

	candidates := &IntHeap{}
	for i := 0; i+1 < n; i++ {
		if consecutive(s[i], s[i+1]) {
			heap.Push(candidates, i)
		}
	}

	head := 0
	for candidates.Len() > 0 {
		left := heap.Pop(candidates).(int)
		right := next[left]
		if right == -1 || !consecutive(s[left], s[right]) {
			continue
		}

		before := prev[left]
		after := next[right]
		if before == -1 {
			head = after
		} else {
			next[before] = after
		}
		if after != -1 {
			prev[after] = before
		}
		prev[left] = -1
		next[left] = -1
		prev[right] = -1
		next[right] = -1

		if before != -1 && after != -1 && consecutive(s[before], s[after]) {
			heap.Push(candidates, before)
		}
	}

	result := make([]byte, 0, n)
	for i := head; i != -1; i = next[i] {
		result = append(result, s[i])
	}
	return string(result)
}

type IntHeap []int

func (h IntHeap) Len() int {
	return len(h)
}

func (h IntHeap) Less(i, j int) bool {
	return h[i] < h[j]
}

func (h IntHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *IntHeap) Push(x any) {
	*h = append(*h, x.(int))
}

func (h *IntHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

func main() {
	// result: "c"
	// s := "abc"

	// result: ""
	// s := "adcb"

	// result: "db"
	s := "zadb"

	// result: ""
	// s := ""

	result := resultingString(s)
	fmt.Printf("result = %v\n", result)
}
