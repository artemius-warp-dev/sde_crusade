package main

import (
	"fmt"
	"strings"
)

// Key insight: at index i, the number of missing positives before arr[i] is arr[i] - (i + 1)

func findKthPositive(arr []int, k int) int {
	lo, hi := 0, len(arr)-1

	for lo <= hi {
		mid := (lo + hi) / 2
		// Count of missing positives up to arr[mid]: arr[mid] - (mid + 1)
		missingCount := arr[mid] - (mid + 1)

		if missingCount < k {
			// Not enough missing numbers on the left side, move right

			lo = mid + 1
		} else {
			// Enough or more missing numbers, move left to narrow down

			hi = mid - 1
		}
	}
	return lo + k
}

func main() {
	type testCase struct {
		arr []int
		k   int
	}

	testCases := []testCase{
		{[]int{1, 3, 5, 7, 9}, 3},
		{[]int{2, 5, 10, 15, 20}, 7},
		{[]int{5, 10, 15}, 4},
		{[]int{1, 2, 4, 6, 8, 10}, 5},
		{[]int{3, 6, 9, 12}, 10},
	}

	for i, tc := range testCases {
		result := findKthPositive(tc.arr, tc.k)
		fmt.Printf("%d.\tInput array: %v\n", i+1, tc.arr)
		fmt.Printf("\tTarget: %d\n", tc.k)
		fmt.Printf("\tResult: %d\n", result)
		fmt.Println(strings.Repeat("-", 100))
	}
}
