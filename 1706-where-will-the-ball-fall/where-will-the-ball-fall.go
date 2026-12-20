// Package wherewilltheballfall is LeetCode problem 1706, Where Will the Ball Fall.
//
// Return the column each ball falls out of when dropped into a box of diagonal boards, or -1 if it gets stuck.
//
// https://leetcode.com/problems/where-will-the-ball-fall/
//
// You have a 2-D grid of size m x n representing a box, and you have n balls. The box is open on the top and bottom sides.
//
// Each cell in the box has a diagonal board spanning two corners of the cell that can redirect a ball to the right or to the left.
//
// - A board that redirects the ball to the right spans the top-left corner to the bottom-right corner and is represented in the grid as 1.
// - A board that redirects the ball to the left spans the top-right corner to the bottom-left corner and is represented in the grid as -1.
//
// We drop one ball at the top of each column of the box. Each ball can get stuck in the box or fall out of the bottom. A ball gets stuck if it hits a "V" shaped pattern between two boards or if a board redirects the ball into either wall of the box.
//
// Return an array answer of size n where answer[i] is the column that the ball falls out of at the bottom after dropping the ball from the i^th column at the top, or -1 if the ball gets stuck in the box.
//
// Constraints:
//
// - m == grid.length
// - n == grid[i].length
// - 1 <= m, n <= 100
// - grid[i][j] is 1 or -1.
package wherewilltheballfall

func findBall(grid [][]int) []int {
	// Approach: Simulate each ball row by row, moving it along the board's slope and stopping it at a wall or a V-shaped pair.
	m, n := len(grid), len(grid[0])

	// `answer[i]` is the column that the ball falls out of at the bottom after dropping the ball from the `i^(th)` column at the top, or `-1` if the ball gets stuck in the box.
	answer := make([]int, n)

BALLS:
	for i := range n {
		pos := i
		for level := range m {
			if grid[level][pos] == 1 {
				if pos == n-1 || grid[level][pos+1] == -1 {
					answer[i] = -1
					// fmt.Printf("hit V: grid[%d][%d]: %v - %t\n", level, pos+1, grid[level][pos+1], pos == n)
					continue BALLS
				}

				pos++
			} else {
				if pos == 0 || grid[level][pos-1] == 1 {
					answer[i] = -1
					// fmt.Printf("hit V: grid[%d][%d]: %v - %t\n", level, pos-1, grid[level][pos-1], level == 0)
					continue BALLS
				}

				pos--
			}
		}

		answer[i] = pos
	}

	return answer
}
