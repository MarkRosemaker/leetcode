// Package houserobberii is LeetCode problem 213, House Robber II.
//
// Return the maximum amount of money you can rob tonight without alerting the police, given the houses are arranged in a circle.
//
// https://leetcode.com/problems/house-robber-ii/
//
// You are a professional robber planning to rob houses along a street. Each house has a certain amount of money stashed. All houses at this place are arranged in a circle. That means the first house is the neighbor of the last one. Meanwhile, adjacent houses have a security system connected, and it will automatically contact the police if two adjacent houses were broken into on the same night.
//
// Given an integer array nums representing the amount of money of each house, return the maximum amount of money you can rob tonight without alerting the police.
//
// Constraints:
//
// - 1 <= nums.length <= 100
// - 0 <= nums[i] <= 1000
package houserobberii

func rob(nums []int) int {
	// Approach: Use dynamic programming to handle the circular arrangement of houses by considering two cases: excluding the first house or excluding the last house.
	if len(nums) == 1 {
		return nums[0]
	}

	// "sameParity" can be thought of as "last time we robbed a house of the same parity"
	// "diffParity" can be thought of as "last time we robbed a house of a different parity"
	// the suffix 1 means we don't include the first house, this way we can rob the second and last house
	// the suffix 2 means we only start from the third house, this way we can rob the first house
	sameParity1, diffParity1, sameParity2, diffParity2 := 0, nums[1], 0, 0
	for _, num := range nums[2:] {
		sameParity1, diffParity1 = diffParity1, max(num+sameParity1, diffParity1)
		sameParity2, diffParity2 = diffParity2, max(num+sameParity2, diffParity2)
	}

	sameParity2, diffParity2 = diffParity2, max(nums[0]+sameParity2, diffParity2)

	return max(sameParity1, diffParity1, sameParity2, diffParity2)
}
