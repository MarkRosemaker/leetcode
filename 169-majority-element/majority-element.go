// Package majorityelement is LeetCode problem 169, Majority Element.
//
// Return the element that appears more than n/2 times in an array.
//
// https://leetcode.com/problems/majority-element/
//
// Given an array nums of size n, return the majority element.
//
// The majority element is the element that appears more than ⌊n / 2⌋ times. You may assume that the majority element always exists in the array.
//
// Constraints:
//
// - n == nums.length
// - 1 <= n <= 5 * 10^4
// - -10^9 <= nums[i] <= 10^9
// - The input is generated such that a majority element will exist in the array.
//
// Follow-up: Could you solve the problem in linear time and in O(1) space?
package majorityelement

func majorityElement(nums []int) int {
	// Approach: Use Boyer-Moore voting, keeping a candidate and a count that each different number decrements.
	// initialize with the first element
	candidate := nums[0]
	count := 1

	for _, num := range nums[1:] {
		// if it's our candidate, increase the count
		if num == candidate {
			count++
			continue
		}

		// num effectively "balances out" the current candidate
		if count > 0 {
			count--
			continue
		}

		// set a new candidate
		candidate = num
		count = 1
	}

	return candidate
}
