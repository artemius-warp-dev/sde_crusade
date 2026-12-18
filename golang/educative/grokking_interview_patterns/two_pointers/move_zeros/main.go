package main

import (
	"fmt"
	"strings"
)

func moveZeroes(nums []int) {
	left := 0

	for right := 0; right < len(nums); right++ {
		if nums[right] != 0 {
			nums[left], nums[right] = nums[right], nums[left]
			left++
		}
	}

}

func formatArray(arr []int) string {
	parts := make([]string, len(arr))
	for i, v := range arr {
		parts[i] = fmt.Sprintf("%d", v)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func main() {
	// Define 5 test cases
	testCases := [][]int{
		{4, 0, 5, 0, 0, 3},
		{0, 0, 1},
		{7, 8, 9, 1},
		{0, -5, 0, 2147483647, -2147483648},
		{0, 0, 0, 42},
	}

	for idx, nums := range testCases {
		// Keep a copy of the input for display purposes before in-place modification
		inputDisplay := make([]int, len(nums))
		copy(inputDisplay, nums)
		moveZeroes(nums)
		fmt.Printf("%d.\tInput array: %s\n", idx+1, formatArray(inputDisplay))
		fmt.Printf("\tResult: %s\n", formatArray(nums))
		fmt.Println(strings.Repeat("-", 100))
	}
}
