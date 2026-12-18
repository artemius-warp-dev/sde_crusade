package main

import (
	"fmt"
	"strings"
)

func reachingPoints(sx, sy, tx, ty int) bool {
	for tx >= sx && ty >= sy {
		// If we've reached the source, return true
		if tx == sx && ty == sy {
			return true
		}
		// If tx > ty, the last operation must have been (tx - ty, ty) -> (tx, ty)
		if tx > ty {
			// If ty equals sy, check if (tx - sx) is divisible by ty
			if ty == sy {
				return (tx-sx)%ty == 0
			}
			// Reduce tx by as many multiples of ty as possible
			tx %= ty
		} else {
			// if tx equals sx, check if (ty - sy) is divisible by tx
			if tx == sx {
				return (ty-sy)%tx == 0
			}
			// Reduce ty by as many multiples of tx as possible
			ty %= tx
		}
	}
	// if tx or ty goes below sx or sy, it's impossible
	return false
}

func main() {
	// Define test cases as slices of {sx, sy, tx, ty}
	testCases := [][4]int{
		{2, 3, 8, 45},
		{1, 2, 1, 1000000000},
		{5, 7, 5, 19},
		{3, 3, 12, 9},
		{2, 5, 7, 19},
	}

	// Iterate over each test case and print formatted results
	for i, tc := range testCases {
		sx, sy, tx, ty := tc[0], tc[1], tc[2], tc[3]
		result := reachingPoints(sx, sy, tx, ty)
		fmt.Printf("%d.\tInput: sx = %d, sy = %d, tx = %d, ty = %d\n", i+1, sx, sy, tx, ty)
		fmt.Printf("\tResult: %v\n", result)
		fmt.Println(strings.Repeat("-", 100))
	}
}
