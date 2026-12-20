// Package singlenumber is LeetCode problem 136, Single Number.
//
// Find the element that appears once when every other appears twice, in linear time and constant space.
//
// https://leetcode.com/problems/single-number/
//
// Given a non-empty array of integers nums, every element appears twice except for one. Find that single one.
//
// You must implement a solution with a linear runtime complexity and use only constant extra space.
//
// Constraints:
//
// - 1 <= nums.length <= 3 * 10^4
// - -3 * 10^4 <= nums[i] <= 3 * 10^4
// - Each element in the array appears twice except for one element which appears only once.
package singlenumber

func singleNumber(nums []int) int {
	// Approach: XOR all numbers so that pairs cancel out and only the single number remains.
	res := 0
	for _, num := range nums {
		// When we XOR a number with itself, the result is 0. When we XOR a number with 0, the result is the number itself.
		// Since every number appears twice except for one number, if we XOR all numbers together, all the pairs will cancel out (become 0), and we'll be left with the single number.
		res ^= num
	}

	return res
}
