// Package pacificatlanticwaterflow is LeetCode problem 417, Pacific Atlantic Water Flow.
//
// Return a list of grid coordinates where rain water can flow to both the Pacific and Atlantic oceans.
//
// https://leetcode.com/problems/pacific-atlantic-water-flow/
//
// There is an m x n rectangular island that borders both the Pacific Ocean and Atlantic Ocean. The Pacific Ocean touches the island's left and top edges, and the Atlantic Ocean touches the island's right and bottom edges.
//
// The island is partitioned into a grid of square cells. You are given an m x n integer matrix heights where heights[r][c] represents the height above sea level of the cell at coordinate (r, c).
//
// The island receives a lot of rain, and the rain water can flow to neighboring cells directly north, south, east, and west if the neighboring cell's height is less than or equal to the current cell's height. Water can flow from any cell adjacent to an ocean into the ocean.
//
// Return a 2D list of grid coordinates result where result[i] = [r_i, c_i] denotes that rain water can flow from cell (r_i, c_i) to both the Pacific and Atlantic oceans.
//
// Constraints:
//
// - m == heights.length
// - n == heights[r].length
// - 1 <= m, n <= 200
// - 0 <= heights[r][c] <= 10^5
package pacificatlanticwaterflow

func pacificAtlantic(heights [][]int) [][]int {
	// Approach: Use DFS to mark cells that can flow to each ocean starting from the borders, then find cells that can flow to both oceans.
	m := len(heights)
	n := len(heights[0])

	// initialize 2D grids that record whether a tile flows into pacific or atlantic
	pacific := make([][]bool, m)
	atlantic := make([][]bool, m)
	for r := range m {
		pacific[r] = make([]bool, n)
		atlantic[r] = make([]bool, n)
	}

	// mark marks a flowgrid
	var mark func(flowgrid [][]bool, r, c int)

	mark = func(flowgrid [][]bool, r, c int) {
		if flowgrid[r][c] {
			return // already marked
		}

		flowgrid[r][c] = true

		height := heights[r][c]

		// mark top neighbor
		if 0 < r && height <= heights[r-1][c] {
			mark(flowgrid, r-1, c)
		}

		// mark left neighbor
		if 0 < c && height <= heights[r][c-1] {
			mark(flowgrid, r, c-1)
		}

		// mark bottom neighbor
		if r < m-1 && height <= heights[r+1][c] {
			mark(flowgrid, r+1, c)
		}

		// mark right neighbor
		if c < n-1 && height <= heights[r][c+1] {
			mark(flowgrid, r, c+1)
		}
	}

	for c := range n {
		// top always flows into the pacific
		mark(pacific, 0, c)
		// bottom always flows into the atlantic
		mark(atlantic, m-1, c)
	}

	for r := range m {
		// left always flows into the pacific
		mark(pacific, r, 0)
		// right always flows into the atlantic
		mark(atlantic, r, n-1)
	}

	res := [][]int{}
	for r := range m {
		for c := range n {
			if pacific[r][c] && atlantic[r][c] {
				res = append(res, []int{r, c})
			}
		}
	}

	return res
}
