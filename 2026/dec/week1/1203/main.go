package main

import (
	"fmt"
)

func sortItems(n int, m int, group []int, beforeItems [][]int) []int {
	groupId := m
	for i, id := range group {
		if id == -1 {
			group[i] = groupId
			groupId++
		}
	}

	itemGraph := make([][]int, n)
	itemIndegree := make([]int, n)
	groupGraph := make([][]int, groupId)
	groupIndegree := make([]int, groupId)

	for curr, items := range beforeItems {
		for _, prev := range items {
			itemGraph[prev] = append(itemGraph[prev], curr)
			itemIndegree[curr]++

			if group[curr] != group[prev] {
				groupGraph[group[prev]] = append(groupGraph[group[prev]], group[curr])
				groupIndegree[group[curr]]++
			}
		}
	}

	itemOrder := topologicalSort(itemGraph, itemIndegree)
	groupOrder := topologicalSort(groupGraph, groupIndegree)

	if len(itemOrder) == 0 || len(groupOrder) == 0 {
		return []int{}
	}

	orderedGroups := make([][]int, groupId)
	for _, item := range itemOrder {
		orderedGroups[group[item]] = append(orderedGroups[group[item]], item)
	}

	result := make([]int, 0, n)
	for _, groupIndex := range groupOrder {
		for _, val := range orderedGroups[groupIndex] {
			result = append(result, val)
		}
	}

	return result
}

func topologicalSort(graph [][]int, indegree []int) []int {
	result := make([]int, 0, len(graph))
	queue := make([]int, 0, len(graph))

	for node, degree := range indegree {
		if degree == 0 {
			queue = append(queue, node)
		}
	}

	for head := 0; head < len(queue); head++ {
		curr := queue[head]
		result = append(result, curr)

		for _, prev := range graph[curr] {
			indegree[prev]--
			if indegree[prev] == 0 {
				queue = append(queue, prev)
			}
		}
	}

	if len(result) == len(graph) {
		return result
	}

	return []int{}
}

func main() {
	// result: [6,3,4,1,5,2,0,7]
	// n := int(8)
	// m := int(2)
	// group := []int{-1,-1,1,0,0,1,0,-1}
	// beforeItems := [][]int{{},{6},{5},{6},{3,6},{},{},{}}

	// result: []
	n := int(8)
	m := int(2)
	group := []int{-1, -1, 1, 0, 0, 1, 0, -1}
	beforeItems := [][]int{{}, {6}, {5}, {6}, {3}, {}, {4}, {}}

	// result:
	// n := int(0)
	// m := int(0)
	// group := []int{}
	// beforeItems := [][]int{}

	result := sortItems(n, m, group, beforeItems)
	fmt.Printf("result = %v\n", result)
}
