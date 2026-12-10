// Package jumpgame is LeetCode problem 55, Jump Game.
//
// Determine if you can reach the last index of the array given maximum jump lengths at each position.
//
// https://leetcode.com/problems/jump-game/
//
// You are given an integer array nums. You are initially positioned at the array's first index, and each element in the array represents your maximum jump length at that position.
//
// Return true if you can reach the last index, or false otherwise.
//
// Constraints:
//
// - 1 <= nums.length <= 10^4
// - 0 <= nums[i] <= 10^5
package jumpgame

import (
	"slices"
)

func canJump(nums []int) bool {
	// Approach: Iterate backward and adjust the reachable index based on jump lengths.
	idxReachesEnd := len(nums) - 1
	for i, step := range slices.Backward(nums) {
		if idxReachesEnd <= i+step {
			idxReachesEnd = i // current index can reach the end
		}
	}

	return idxReachesEnd == 0
}
