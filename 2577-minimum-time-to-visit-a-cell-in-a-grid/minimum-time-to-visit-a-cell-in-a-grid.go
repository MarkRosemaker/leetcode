// Package minimumtimetovisitacellinagrid is LeetCode problem 2577, Minimum Time to Visit a Cell In a Grid.
//
// Return the minimum time to reach the bottom-right cell of a grid whose cells open at given times, or -1.
//
// https://leetcode.com/problems/minimum-time-to-visit-a-cell-in-a-grid/
//
// You are given a m x n matrix grid consisting of non-negative integers where grid[row][col] represents the minimum time required to be able to visit the cell (row, col), which means you can visit the cell (row, col) only when the time you visit it is greater than or equal to grid[row][col].
//
// You are standing in the top-left cell of the matrix in the 0^th second, and you must move to any adjacent cell in the four directions: up, down, left, and right. Each move you make takes 1 second.
//
// Return the minimum time required in which you can visit the bottom-right cell of the matrix. If you cannot visit the bottom-right cell, then return -1.
//
// Constraints:
//
// - m == grid.length
// - n == grid[i].length
// - 2 <= m, n <= 1000
// - 4 <= m * n <= 10^5
// - 0 <= grid[i][j] <= 10^5
// - grid[0][0] == 0
package minimumtimetovisitacellinagrid

import (
	"container/heap"
)

// Directions for moving up, down, left, right.
var directions = [][2]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}

func minimumTime(grid [][]int) int {
	// Approach: Use Dijkstra with a min-heap over arrival times, waiting by stepping back and forth so each arrival keeps the right parity.
	// Early exit: if both adjacent cells from (0,0) are blocked at time 1, impossible
	if grid[0][1] > 1 && grid[1][0] > 1 {
		return -1
	}

	// NOTE: We can kill time by going back and forth two cells, so there is a solution.

	rows, cols := len(grid), len(grid[0])

	// visited[i] stores if cell (i/cols, i%cols) has been visited
	visited := make([]bool, rows*cols)

	// Start from the top-left cell at time 0
	h := &MinHeap{{time: 0, coordinates: 0, index: 0}}

	// We want to reach the bottom-right cell
	target := rows*cols - 1

	for { // NOTE: h.Len() > 0 is guaranteed by the initial check and constraints
		cur := heap.Pop(h).(*Cell)

		// If we've already visited this cell, skip
		if visited[cur.coordinates] {
			continue
		}

		// Mark this cell as visited
		visited[cur.coordinates] = true

		// If we've reached the bottom-right cell, return the time
		if cur.coordinates == target {
			return cur.time
		}

		// Explore all adjacent cells
		r, c := cur.coordinates/cols, cur.coordinates%cols
		for _, dir := range directions {
			row, col := r+dir[0], c+dir[1]
			// Skip out-of-bounds cells
			if row < 0 || row >= rows || col < 0 || col >= cols {
				continue
			}

			// If we've already visited this cell, continue
			coord := row*cols + col
			if visited[coord] {
				continue
			}

			nextTime := cur.time + 1
			if nextTime < grid[row][col] {
				// If the difference is odd, we need to wait an extra second
				nextTime = grid[row][col] + (grid[row][col]-nextTime)%2
			}

			heap.Push(h, &Cell{time: nextTime, coordinates: coord})
		}
	}
}

// Cell represents a cell in the grid with its time, position, and heap index.
type Cell struct {
	time        int
	coordinates int
	index       int
}

// MinHeap implements a min-heap for Cell based on time.
type MinHeap []*Cell

// Len implements heap.Interface.
func (h MinHeap) Len() int { return len(h) }

// Less implements heap.Interface.
func (h MinHeap) Less(i, j int) bool { return h[i].time < h[j].time }

// Swap swaps two nodes in the heap and updates their indices.
func (h MinHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].index = i
	h[j].index = j
}

// Push adds a new node to the heap.
func (h *MinHeap) Push(x any) {
	item := x.(*Cell)
	item.index = len(*h)
	*h = append(*h, item)
}

// Pop removes and returns the node with the smallest time from the heap.
func (h *MinHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	old[n-1] = nil  // don't stop the GC from reclaiming the item eventually
	item.index = -1 // for safety
	*h = old[0 : n-1]

	return item
}
