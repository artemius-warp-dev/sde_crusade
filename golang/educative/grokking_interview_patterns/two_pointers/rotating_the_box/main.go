package main

import (
	"fmt"
	"strings"
)

func rotateTheBox(boxGrid [][]byte) [][]byte {
	m := len(boxGrid)
	n := len(boxGrid[0])
	// Step 1: Apply gravity to each row using two pointers
	// Stones fall to the right (toward the last column) before rotation
	for row := 0; row < m; row++ {
		// 'emptySlot' pointer tracks the next available position for a stone to fall into
		emptySlot := n - 1
		// Traverse each row from right to left

		for col := n - 1; col >= 0; col-- {
			if boxGrid[row][col] == '*' {
				// Obstacle found: reset emptySlot to just left of obstacle
				emptySlot = col - 1
			} else if boxGrid[row][col] == '#' {
				// Stone found: move it to emptySlot position

				boxGrid[row][col] = '.'
				boxGrid[row][emptySlot] = '#'
				emptySlot--
			}
		}
	}
	// Step 2: Rotate the box 90 degrees clockwise
	// New matrix dimensions: n rows x m cols
	rotated := make([][]byte, n)
	for i := range rotated {
		rotated[i] = make([]byte, m)
		for j := range rotated[i] {
			rotated[i][j] = '.'
		}
	}

	for row := 0; row < m; row++ {
		for col := 0; col < n; col++ {
			// Clockwise rotation mapping: (row, col) -> (col, m - 1 - row)

			rotated[col][m-1-row] = boxGrid[row][col]
		}
	}
	return rotated
}

func printRow(rowLine []byte) string {
	parts := make([]string, len(rowLine))
	for i, c := range rowLine {
		parts[i] = fmt.Sprintf("'%c'", c)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func main() {
	// Define 5 distinct test cases
	testCases := [][][]byte{
		// Test case 1: Single column box with stones and obstacle
		{{'#'}, {'*'}, {'#'}, {'.'}},

		// Test case 2: 2x5 box with mixed content
		{{'#', '.', '.', '#', '*'},
			{'.', '#', '#', '.', '.'}},

		// Test case 3: 3x3 box with all stones
		{{'#', '#', '#'},
			{'#', '#', '#'},
			{'#', '#', '#'}},

		// Test case 4: 3x4 box with obstacles blocking different sections
		{{'#', '*', '#', '.'},
			{'.', '*', '.', '#'},
			{'#', '.', '*', '#'}},

		// Test case 5: 4x3 box with scattered stones and empty spaces
		{{'.', '#', '.'},
			{'#', '.', '#'},
			{'.', '.', '*'},
			{'#', '#', '.'}},
	}

	// Iterate through each test case and display results
	for i, boxGrid := range testCases {
		// Deep copy input since it's modified in place
		gridCopy := make([][]byte, len(boxGrid))
		for r, row := range boxGrid {
			gridCopy[r] = make([]byte, len(row))
			copy(gridCopy[r], row)
		}
		result := rotateTheBox(gridCopy)

		fmt.Printf("%d.\tboxGrid:\n", i+1)
		for _, rowLine := range boxGrid {
			fmt.Printf("\t  %s\n", printRow(rowLine))
		}
		fmt.Printf("\n\tResult (rotated):\n")
		for _, rowLine := range result {
			fmt.Printf("\t  %s\n", printRow(rowLine))
		}
		fmt.Println(strings.Repeat("-", 100))
	}
}
