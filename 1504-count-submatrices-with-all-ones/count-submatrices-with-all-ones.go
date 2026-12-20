// Package countsubmatriceswithallones is LeetCode problem 1504, Count Submatrices With All Ones.
//
// Return the number of submatrices of a binary matrix that have all ones.
//
// https://leetcode.com/problems/count-submatrices-with-all-ones/
//
// Given an m x n binary matrix mat, return the number of submatrices that have all ones.
//
// Constraints:
//
// - 1 <= m, n <= 150
// - mat[i][j] is either 0 or 1.
package countsubmatriceswithallones

func numSubmat(mat [][]int) int {
	// Approach: Build column heights of ones row by row and use a monotonic stack to count rectangles ending at each column.
	m, n := len(mat), len(mat[0])
	count := 0

	height := make([]int, n)
	for r := range m {
		// Update Height
		for c := range n {
			if mat[r][c] == 0 {
				height[c] = 0
			} else {
				height[c]++
			}
		}

		// Calculate the number of rectangles with this column as base using monotonic stack
		stack := []int{}

		top := -1
		rectCount := make([]int, n)
		for c := range n {
			// Pop until the stack is empty or the top is less than the current height
			for ; top > -1; top-- {
				if height[stack[top]] < height[c] {
					break
				}
			}

			// Calculate the number of rectangles with this column as base
			if top == -1 {
				// Stack is empty
				// All previous columns are higher than the current column
				// So the number of rectangles is height[c] * (c + 1)
				rectCount[c] = height[c] * (c + 1)
			} else {
				// Stack is not empty
				// The previous column is lower than the current column
				// So the number of rectangles is the number of rectangles
				// with the previous column as base plus the number of new rectangles
				// formed by adding the current column
				prev := stack[top]
				rectCount[c] = rectCount[prev] + height[c]*(c-prev)
			}

			// Add the number of rectangles with this column as base to the total count
			count += rectCount[c]

			// Push the current column to the stack
			top++
			if top < len(stack) {
				stack[top] = c // Reuse space
			} else {
				stack = append(stack, c)
			}
		}
	}

	return count
}
