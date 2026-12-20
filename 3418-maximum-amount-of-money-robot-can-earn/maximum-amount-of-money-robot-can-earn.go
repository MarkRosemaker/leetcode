// Package maximumamountofmoneyrobotcanearn is LeetCode problem 3418, Maximum Amount of Money Robot Can Earn.
//
// Return the maximum coins a robot can collect on its way across a grid, neutralizing robbers in at most two cells.
//
// https://leetcode.com/problems/maximum-amount-of-money-robot-can-earn/
//
// You are given an m x n grid. A robot starts at the top-left corner of the grid (0, 0) and wants to reach the bottom-right corner (m - 1, n - 1). The robot can move either right or down at any point in time.
//
// The grid contains a value coins[i][j] in each cell:
//
// - If coins[i][j] >= 0, the robot gains that many coins.
// - If coins[i][j] < 0, the robot encounters a robber, and the robber steals the absolute value of coins[i][j] coins.
//
// The robot has a special ability to neutralize robbers in at most 2 cells on its path, preventing them from stealing coins in those cells.
//
// Note: The robot's total coins can be negative.
//
// Return the maximum profit the robot can gain on the route.
//
// Constraints:
//
// - m == coins.length
// - n == coins[i].length
// - 1 <= m, n <= 500
// - -1000 <= coins[i][j] <= 1000
package maximumamountofmoneyrobotcanearn

import "math"

const maxNeutralizations = 3 // Number of possible neutralization counts (0, 1, or 2).

type (
	// dpState represents the maximum profit achievable at a given cell for each possible number
	// of neutralizations used (0, 1, or 2). The index corresponds to the count of neutralizations
	// already performed.
	dpState = [maxNeutralizations]int
	// memoRow is a row of the memoization table; each cell holds a dpState.
	memoRow = []dpState
	// memoTable is the complete memoization table for all cells.
	memoTable = []memoRow
)

var nilValue = dpState{math.MinInt, math.MinInt, math.MinInt}

// solver encapsulates the problem data and provides a memoized DFS to compute dpState for each cell.
type solver struct {
	coins [][]int
	memo  memoTable
}

func maximumAmount(coins [][]int) int {
	// Approach: Recurse with memoization from the bottom-right cell, keeping the best profit for each number of neutralizations used.
	m, n := len(coins), len(coins[0])

	// Initialize the memoization table.
	memo := make(memoTable, m)
	for i := range m {
		memo[i] = make(memoRow, n)
		for j := range n {
			memo[i][j] = nilValue
		}
	}

	solver := &solver{
		coins: coins,
		memo:  memo,
	}

	// The answer is the maximum profit at the destination (bottom-right cell) after having used
	// exactly 2 neutralizations (i.e., the maximum neutralizations allowed). However, since the
	// dpState for each cell holds the maximum profit for 0, 1, and 2 neutralizations, we take the
	// value corresponding to 2 neutralizations (index 2).
	state := solver.solveCell(m-1, n-1)

	return state[maxNeutralizations-1]
}

func (p solver) solveCell(i, j int) dpState {
	// If this state is already computed, return it.
	if p.memo[i][j] != nilValue {
		return p.memo[i][j]
	}

	// Initialize bestState with the bestState values from the predecessors for each neutralization count.
	bestState := dpState{}

	// Retrieve the best dpState from the two possible predecessor cells: from above (i-1, j) and from left (i, j-1).
	switch {
	case i > 0 && j > 0:
		fromAbove := p.solveCell(i-1, j)
		fromLeft := p.solveCell(i, j-1)
		bestState = dpState{
			max(fromAbove[0], fromLeft[0]),
			max(fromAbove[1], fromLeft[1]),
			max(fromAbove[2], fromLeft[2]),
		}
	case i > 0:
		bestState = p.solveCell(i-1, j)
	case j > 0:
		bestState = p.solveCell(i, j-1)
	}

	// Transition: For a given number of neutralizations already used, we have two choices at the current cell:
	//   1. Use the cell's value normally (add it to the profit).
	//   2. If the cell has a robber (negative value) and we have neutralizations left, we can neutralize it (i.e., treat its value as 0). This uses up one neutralization.
	//
	// We compute these transitions in descending order of neutralization count (from 2 down to 0)
	// to avoid overwriting values that are still needed. The final bestState for each k is the
	// maximum of:
	//   - The profit from the predecessor with k neutralizations plus the current cell's value.
	//   - The profit from the predecessor with k-1 neutralizations (if we choose to neutralize
	//     the current cell, which only makes sense when currValue < 0 and k > 0).
	currValue := p.coins[i][j]

	for n := range maxNeutralizations {
		if k := maxNeutralizations - n - 1; k > 0 {
			bestState[k] = max(bestState[k]+currValue, bestState[k-1])
		} else {
			bestState[k] += currValue
		}
	}

	// Store the computed state in the memoization table and return it.
	p.memo[i][j] = bestState

	return bestState
}
