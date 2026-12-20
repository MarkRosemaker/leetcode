// Package countsubmatriceswithequalfrequencyofxandy is LeetCode problem 3212, Count Submatrices With Equal Frequency of X and Y.
//
// Return the number of submatrices containing the top-left cell with equal numbers of 'X' and 'Y' and at least one 'X'.
//
// https://leetcode.com/problems/count-submatrices-with-equal-frequency-of-x-and-y/
//
// Given a 2D character matrix grid, where grid[i][j] is either 'X', 'Y', or '.', return the number of submatrices that contain:
//
// - grid[0][0]
// - an equal frequency of 'X' and 'Y'.
// - at least one 'X'.
//
// Constraints:
//
// - 1 <= grid.length, grid[i].length <= 1000
// - grid[i][j] is either 'X', 'Y', or '.'.
package countsubmatriceswithequalfrequencyofxandy

func numberOfSubmatrices(grid [][]byte) int {
	// Approach: Count submatrices anchored at the top-left by adding each row's running X and Y counts to per-column prefix totals.
	rows, cols := len(grid), len(grid[0])

	// colCount[j] = count of 'X' and 'Y' in rectangle from (0,0) to (i,j)
	colCountX := make([]int, cols)

	colCountY := make([]int, cols)
	total := 0
	for row := range rows {
		// rowCumulative[0] = cumulative X and Y count in current row from col 0..j
		rowCumulativeX, rowCumulativeY := 0, 0
		for col := range cols {
			// Update cumulative counts for this row
			switch grid[row][col] {
			case 'X':
				rowCumulativeX++
			case 'Y':
				rowCumulativeY++
			}

			// Add the row's cumulative counts to the column prefix counts
			colCountX[col] += rowCumulativeX
			colCountY[col] += rowCumulativeY

			// Check condition: equal counts and at least one X
			if colCountX[col] == colCountY[col] && colCountX[col] > 0 {
				total++
			}
		}
	}

	return total
}
