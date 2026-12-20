// Package countcellsinoverlappinghorizontalandverticalsubstrings is LeetCode problem 3529, Count Cells in Overlapping Horizontal and Vertical Substrings.
//
// Count the cells of a grid that lie in both a horizontal and a vertical wrapping occurrence of a pattern.
//
// https://leetcode.com/problems/count-cells-in-overlapping-horizontal-and-vertical-substrings/
//
// You are given an m x n matrix grid consisting of characters and a string pattern.
//
// A horizontal substring is a contiguous sequence of characters read from left to right. If the end of a row is reached before the substring is complete, it wraps to the first column of the next row and continues as needed. You do not wrap from the bottom row back to the top.
//
// A vertical substring is a contiguous sequence of characters read from top to bottom. If the bottom of a column is reached before the substring is complete, it wraps to the first row of the next column and continues as needed. You do not wrap from the last column back to the first.
//
// Count the number of cells in the matrix that satisfy the following condition:
//
// - The cell must be part of at least one horizontal substring and at least one vertical substring, where both substrings are equal to the given pattern.
//
// Return the count of these cells.
//
// Constraints:
//
// - m == grid.length
// - n == grid[i].length
// - 1 <= m, n <= 1000
// - 1 <= m * n <= 10^5
// - 1 <= pattern.length <= m * n
// - grid and pattern consist of only lowercase English letters.
package countcellsinoverlappinghorizontalandverticalsubstrings

func countCells(grid [][]byte, pattern string) int {
	// Approach: Use KMP on the row-major and column-major flattenings, mark matched cells with difference arrays, and count cells hit by both.
	m, n := len(grid), len(grid[0])
	numLetters := m * n
	patternLen := len(pattern)

	// Construct horizontal and vertical lines
	horizontal := make([]byte, numLetters)
	vertical := make([]byte, numLetters)
	for r := range m {
		copy(horizontal[r*n:(r+1)*n], grid[r])

		for c := range n {
			vertical[c*m+r] = grid[r][c]
		}
	}

	// Compute LPS for horizontal
	lps1 := getLPS(pattern + "#" + string(horizontal))

	// Compute LPS for vertical
	lps2 := getLPS(pattern + "#" + string(vertical))

	// Create scan1 array
	sz1 := len(lps1)
	scan1 := make([]int, sz1+1)
	for i := range sz1 {
		if lps1[i] == patternLen {
			scan1[i-patternLen+1]++
			scan1[i+1]--
		}
	}

	// Create scan2 array
	sz2 := len(lps2)
	scan2 := make([]int, sz2+1)
	for i := range sz2 {
		if lps2[i] == patternLen {
			scan2[i-patternLen+1]++
			scan2[i+1]--
		}
	}

	// Initialize visited array
	visited := make([][]bool, m)
	for i := range m {
		visited[i] = make([]bool, n)
	}

	// Sweep line counting for horizontal matches
	count1 := 0
	for i := range sz1 {
		if count1 += scan1[i]; count1 > 0 {
			if idx := i - patternLen - 1; idx >= 0 {
				visited[idx/n][idx%n] = true
			}
		}
	}

	// Sweep line counting for vertical matches
	count2 := 0
	count := 0
	for i := range sz2 {
		if count2 += scan2[i]; count2 > 0 {
			if idx := i - patternLen - 1; idx >= 0 {
				// Increase ans only if the current cell is already visited
				if visited[idx%m][idx/m] {
					count++
				}
			}
		}
	}

	return count
}

func getLPS(pattern string) []int {
	n := len(pattern)
	lps := make([]int, n)
	for i := 1; i < n; i++ {
		j := lps[i-1]

		for j > 0 && pattern[i] != pattern[j] {
			j = lps[j-1]
		}

		if pattern[i] == pattern[j] {
			j++
		}

		lps[i] = j
	}

	return lps
}
