// Package gridillumination is LeetCode problem 1001, Grid Illumination.
//
// Return whether each queried cell of a grid is lit, turning off the lamps around it after each query.
//
// https://leetcode.com/problems/grid-illumination/
//
// There is a 2D grid of size n x n where each cell of this grid has a lamp that is initially turned off.
//
// You are given a 2D array of lamp positions lamps, where lamps[i] = [row_i, col_i] indicates that the lamp at grid[row_i][col_i] is turned on. Even if the same lamp is listed more than once, it is turned on.
//
// When a lamp is turned on, it illuminates its cell and all other cells in the same row, column, or diagonal.
//
// You are also given another 2D array queries, where queries[j] = [row_j, col_j]. For the j^th query, determine whether grid[row_j][col_j] is illuminated or not. After answering the j^th query, turn off the lamp at grid[row_j][col_j] and its 8 adjacent lamps if they exist. A lamp is adjacent if its cell shares either a side or corner with grid[row_j][col_j].
//
// Return an array of integers ans, where ans[j] should be 1 if the cell in the j^th query was illuminated, or 0 if the lamp was not.
//
// Constraints:
//
// - 1 <= n <= 10^9
// - 0 <= lamps.length <= 20000
// - 0 <= queries.length <= 20000
// - lamps[i].length == 2
// - 0 <= row_i, col_i < n
// - queries[j].length == 2
// - 0 <= row_j, col_j < n
package gridillumination

func gridIllumination(n int, lamps, queries [][]int) []int {
	// Approach: Use hash maps counting lamps per row, column and both diagonals, and on each lit query turn off lamps in the 3x3 neighbourhood.
	// construct lamp grid recording the position of the lamps
	lampGrid := map[[2]int]struct{}{}

	// vertical, horizontal, and diagonal recording of lamps
	lampsV := map[int]uint32{}
	lampsH := map[int]uint32{}
	lampsD1 := map[int]uint32{}
	lampsD2 := map[int]uint32{}

	// record which lamps are on
	for _, lamp := range lamps {
		row, col := lamp[0], lamp[1]

		pos := [2]int{row, col}
		if _, ok := lampGrid[pos]; ok {
			continue // lamp already recorded
		}

		lampGrid[pos] = struct{}{}

		// record the illumination
		lampsV[row]++
		lampsH[col]++
		lampsD1[col-row]++
		lampsD2[row+col]++
	}

	// define function to turn off a lamp
	turnOffLamp := func(row, col int) {
		if row == -1 || row == n || col == -1 || col == n {
			return // out of bounds
		}

		pos := [2]int{row, col}
		if _, ok := lampGrid[pos]; !ok {
			return // there is no lamp
		}

		delete(lampGrid, pos)

		// dim the illumination
		lampsV[row]--
		lampsH[col]--
		lampsD1[col-row]--
		lampsD2[col+row]--
	}

	res := make([]int, len(queries))
	for j, query := range queries {
		row, col := query[0], query[1]

		// query illumination
		if lampsV[row] == 0 && lampsH[col] == 0 && lampsD1[col-row] == 0 && lampsD2[col+row] == 0 {
			continue // no illumination means no nearby lamp
		}

		res[j] = 1

		// turn off the lamp ...
		turnOffLamp(row, col)

		// ... and its 8 adjacent lamps if they exist
		turnOffLamp(row-1, col-1)
		turnOffLamp(row, col-1)
		turnOffLamp(row+1, col-1)
		turnOffLamp(row+1, col)
		turnOffLamp(row+1, col+1)
		turnOffLamp(row, col+1)
		turnOffLamp(row-1, col+1)
		turnOffLamp(row-1, col)
	}

	return res
}
