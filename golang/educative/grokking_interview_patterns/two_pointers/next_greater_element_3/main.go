package main

import (
	"fmt"
	"strconv"
	"strings"
)

func nextGreaterElement(n int) int {
	digits := []byte(strconv.Itoa(n))
	length := len(digits)

	// Step 1: Find the rightmost digit smaller than the digit to its right (pivot)

	pivot := length - 2
	for pivot >= 0 && digits[pivot] >= digits[pivot+1] {
		pivot--
	}

	// If no pivot found, no greater permutation is possible
	if pivot < 0 {
		return -1
	}

	// Step 2: Find the smallest digit to the right of pivot that is greater than digits[pivot]
	swapIdx := length - 1
	for digits[swapIdx] <= digits[pivot] {
		swapIdx--
	}

	// Step 3: Swap the pivot digit with the found digit
	digits[pivot], digits[swapIdx] = digits[swapIdx], digits[pivot]

	// Step 4: Reverse the suffix to the right of pivot
	left, right := pivot+1, length-1
	for left < right {
		digits[left], digits[right] = digits[right], digits[left]
		left++
		right--
	}

	// Convert back to int64 to safely check 32-bit signed integer range
	result, _ := strconv.ParseInt(string(digits), 10, 64)
	if result <= 2147483647 {
		return int(result)
	}
	return -1

}

func main() {
	testCases := []int{1234, 4321, 534976, 2147483647, 1999999999}

	for i, n := range testCases {
		result := nextGreaterElement(n)
		fmt.Printf("%d.\tn = %d\n", i+1, n)
		fmt.Printf("\tResult: %d\n", result)
		fmt.Println(strings.Repeat("-", 100))
	}
}
