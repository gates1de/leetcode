package main

import (
	"fmt"
)

type Cashier struct {
	n        int
	discount int
	prices   [201]int
	count    int
}

func Constructor(n int, discount int, products []int, prices []int) Cashier {
	cashier := Cashier{
		n:        n,
		discount: discount,
	}
	for i, product := range products {
		cashier.prices[product] = prices[i]
	}
	return cashier
}

func (this *Cashier) GetBill(product []int, amount []int) float64 {
	this.count++
	result := 0
	for i, id := range product {
		result += this.prices[id] * amount[i]
	}
	if this.count%this.n == 0 {
		return float64(result) * float64(100-this.discount) / 100
	}
	return float64(result)
}

func main() {
	// result: [null,500.0,4000.0,800.0,4000.0,4000.0,7350.0,2500.0]
	n := 3
	discount := 50
	products := []int{1, 2, 3, 4, 5, 6, 7}
	prices := []int{100, 200, 300, 400, 300, 200, 100}
	productAmounts := [][2][]int{
		{{1, 2}, {1, 2}},
		{{3, 7}, {10, 10}},
		{{1, 2, 3, 4, 5, 6, 7}, {1, 1, 1, 1, 1, 1, 1}},
		{{4}, {10}},
		{{7, 3}, {10, 10}},
		{{7, 5, 3, 1, 6, 4, 2}, {10, 10, 10, 9, 9, 9, 7}},
		{{2, 3, 5}, {5, 3, 2}},
	}

	// result: []
	// n := 0
	// discount := 0
	// products := []int{}
	// prices := []int{}
	// productAmounts := [][2][]int{}

	obj := Constructor(n, discount, products, prices)
	for _, v := range productAmounts {
		fmt.Printf("obj.GetBill(%v,%v) = %v\n", v[0], v[1], obj.GetBill(v[0], v[1]))
	}
}
