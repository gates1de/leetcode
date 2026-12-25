package main

import (
	"fmt"
)

func flipLights(n int, presses int) int {
	if n <= 0 {
		return 0
	}
	if n > 6 {
		n = 6
	}
	seen := make(map[int]struct{})
	for buttons := 0; buttons < 16; buttons++ {
		count := 0
		for x := buttons; x > 0; x >>= 1 {
			count += x & 1
		}
		if count > presses || (count-presses)&1 != 0 {
			continue
		}
		status := 0
		for i := 1; i <= n; i++ {
			on := 1
			if buttons&1 != 0 {
				on ^= 1
			}
			if i%2 == 0 && buttons&2 != 0 {
				on ^= 1
			}
			if i%2 == 1 && buttons&4 != 0 {
				on ^= 1
			}
			if (i-1)%3 == 0 && buttons&8 != 0 {
				on ^= 1
			}
			status = (status << 1) | on
		}
		seen[status] = struct{}{}
	}
	return len(seen)
}

func main() {
	// result: 2
	// n := 1
	// presses := 1

	// result: 3
	// n := 2
	// presses := 1

	// result: 4
	n := 3
	presses := 1

	// result: 0
	// n := 0
	// presses := 0

	result := flipLights(n, presses)
	fmt.Printf("result = %v\n", result)
}

