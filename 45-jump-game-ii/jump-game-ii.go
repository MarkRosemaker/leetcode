// Package jumpgameii is LeetCode problem 45, Jump Game II.
//
// Return the minimum number of jumps to reach the last index of the array.
//
// https://leetcode.com/problems/jump-game-ii/
//
// You are given a 0-indexed array of integers nums of length n. You are initially positioned at index 0.
//
// Each element nums[i] represents the maximum length of a forward jump from index i. In other words, if you are at index i, you can jump to any index (i + j) where:
//
// - 0 <= j <= nums[i] and
// - i + j < n
//
// Return the minimum number of jumps to reach index n - 1. The test cases are generated such that you can reach index n - 1.
//
// Constraints:
//
// - 1 <= nums.length <= 10^4
// - 0 <= nums[i] <= 1000
// - It's guaranteed that you can reach nums[n - 1].
package jumpgameii

func jump(nums []int) int {
	// Approach: Greedily track the farthest reachable index and count a jump each time the end of the current jump's range is reached.
	jumps := 0
	currentEnd := 0
	farthest := 0

	for pos, jump := range nums[:len(nums)-1] {
		// update the farthest we can jump
		farthest = max(farthest, pos+jump)

		// if our position is the end of where we could jump,
		// we need to add a jump to make it to our farthest point
		if pos == currentEnd {
			jumps++
			currentEnd = farthest
		}
	}

	return jumps
}
