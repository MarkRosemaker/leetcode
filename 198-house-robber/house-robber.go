// Package houserobber is LeetCode problem 198, House Robber.
//
// Return the maximum amount of money you can rob tonight without alerting the police.
//
// https://leetcode.com/problems/house-robber/
//
// You are a professional robber planning to rob houses along a street. Each house has a certain amount of money stashed, the only constraint stopping you from robbing each of them is that adjacent houses have security systems connected and it will automatically contact the police if two adjacent houses were broken into on the same night.
//
// Given an integer array nums representing the amount of money of each house, return the maximum amount of money you can rob tonight without alerting the police.
//
// Constraints:
//
// - 1 <= nums.length <= 100
// - 0 <= nums[i] <= 400
package houserobber

func rob(nums []int) int {
	// Approach: Keep track of the maximum for same parity, different parity.
	// "sameParity" can be thought of as "last time we robbed a house of the same parity"
	// "diffParity" can be thought of as "last time we robbed a house of a different parity"
	var sameParity, diffParity int
	for _, num := range nums {
		sameParity, diffParity = diffParity, max(num+sameParity, diffParity)
	}

	return max(sameParity, diffParity)
}
