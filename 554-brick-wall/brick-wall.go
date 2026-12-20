// Package brickwall is LeetCode problem 554, Brick Wall.
//
// Return the minimum number of bricks a vertical line through a brick wall has to cross.
//
// https://leetcode.com/problems/brick-wall/
//
// There is a rectangular brick wall in front of you with n rows of bricks. The i^th row has some number of bricks each of the same height (i.e., one unit) but they can be of different widths. The total width of each row is the same.
//
// Draw a vertical line from the top to the bottom and cross the least bricks. If your line goes through the edge of a brick, then the brick is not considered as crossed. You cannot draw a line just along one of the two vertical edges of the wall, in which case the line will obviously cross no bricks.
//
// Given the 2D array wall that contains the information about the wall, return the minimum number of crossed bricks after drawing such a vertical line.
//
// Constraints:
//
// - n == wall.length
// - 1 <= n <= 10^4
// - 1 <= wall[i].length <= 10^4
// - 1 <= sum(wall[i].length) <= 2 * 10^4
// - sum(wall[i]) is the same for each row i.
// - 1 <= wall[i][j] <= 2^31 - 1
package brickwall

func leastBricks(wall [][]int) int {
	// Approach: Count the edge positions of every row in a map and cross the wall at the most common edge.
	// Count the gaps for each row
	gaps := map[int]uint16{}
	for _, row := range wall {
		line := 0
		for _, brick := range row[:len(row)-1] {
			// Advance to the next possible line that would not cross a brick this row
			line += brick
			// Count the gap
			gaps[line]++
		}
	}

	var highest uint16
	for _, count := range gaps {
		if count > highest {
			highest = count
		}
	}

	return len(wall) - int(highest)
}
