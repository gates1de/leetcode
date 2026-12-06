package main

import (
	"fmt"
)

func validArrangement(pairs [][]int) [][]int {
	if len(pairs) == 0 {
		return pairs
	}

	idOf := make(map[int]int, len(pairs)*2)
	labels := make([]int, 0, len(pairs)*2)
	graph := make([][]int, 0, len(pairs)*2)
	degree := make([]int, 0, len(pairs)*2)
	getID := func(value int) int {
		if id, ok := idOf[value]; ok {
			return id
		}
		id := len(labels)
		idOf[value] = id
		labels = append(labels, value)
		graph = append(graph, nil)
		degree = append(degree, 0)
		return id
	}

	for _, pair := range pairs {
		from := getID(pair[0])
		to := getID(pair[1])
		graph[from] = append(graph[from], to)
		degree[from]++
		degree[to]--
	}

	start := getID(pairs[0][0])
	for vertex, inOutDegree := range degree {
		if inOutDegree > 0 {
			start = vertex
			break
		}
	}

	stack := make([]int, 1, len(pairs)+1)
	stack[0] = start
	path := make([]int, 0, len(pairs)+1)

	for len(stack) > 0 {
		last := len(stack) - 1
		cur := stack[last]

		if len(graph[cur]) > 0 {
			last := len(graph[cur]) - 1

			stack = append(stack, graph[cur][last])
			graph[cur] = graph[cur][:last]
		} else {
			path = append(path, cur)
			stack = stack[:last]
		}
	}

	for i := range pairs {
		from := labels[path[len(path)-1-i]]
		to := labels[path[len(path)-2-i]]
		pairs[i][0] = from
		pairs[i][1] = to
	}

	return pairs
}

func main() {
	// result: [[11,9],[9,4],[4,5],[5,1]]
	// pairs := [][]int{{5,1},{4,5},{11,9},{9,4}}

	// result: [[1,3],[3,2],[2,1]]
	// pairs := [][]int{{1,3},{3,2},{2,1}}

	// result: [[1,2],[2,1],[1,3]]
	pairs := [][]int{{1, 2}, {1, 3}, {2, 1}}

	// result: []
	// pairs := [][]int{}

	result := validArrangement(pairs)
	fmt.Printf("result = %v\n", result)
}
