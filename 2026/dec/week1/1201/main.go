package main

import (
	"fmt"
)

func nthUglyNumber(n int, a int, b int, c int) int {
	gcd := func(x, y int64) int64 {
		for y != 0 {
			x, y = y, x%y
		}
		return x
	}
	lcm := func(x, y int64) int64 {
		return x / gcd(x, y) * y
	}

	aa := int64(a)
	bb := int64(b)
	cc := int64(c)
	ab := lcm(aa, bb)
	ac := lcm(aa, cc)
	bc := lcm(bb, cc)
	abc := lcm(ab, cc)
	target := int64(n)
	left, right := int64(1), int64(2_000_000_000)
	for left < right {
		mid := left + (right-left)/2
		count := mid/aa + mid/bb + mid/cc - mid/ab - mid/ac - mid/bc + mid/abc
		if count >= target {
			right = mid
		} else {
			left = mid + 1
		}
	}
	return int(left)
}

func main() {
	// result: 4
	// n := 3
	// a := 2
	// b := 3
	// c := 5

	// result: 6
	// n := 4
	// a := 2
	// b := 3
	// c := 4

	// result: 10
	n := 5
	a := 2
	b := 11
	c := 13

	// result: 0
	// n := 0
	// a := 0
	// b := 0
	// c := 0

	result := nthUglyNumber(n, a, b, c)
	fmt.Printf("result = %v\n", result)
}
