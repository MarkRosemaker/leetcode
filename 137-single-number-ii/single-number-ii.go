// Package singlenumberii is LeetCode problem 137, Single Number II.
//
// Find the element that appears once when every other appears three times, in linear time and constant space.
//
// https://leetcode.com/problems/single-number-ii/
//
// Given an integer array nums where every element appears three times except for one, which appears exactly once. Find the single element and return it.
//
// You must implement a solution with a linear runtime complexity and use only constant extra space.
//
// Constraints:
//
// - 1 <= nums.length <= 3 * 10^4
// - -2^31 <= nums[i] <= 2^31 - 1
// - Each element in nums appears exactly three times except for one element which appears once.
package singlenumberii

func singleNumber(nums []int) int {
	// Approach: Use two bitmasks to track each bit's count modulo 3, so the bits of the single number remain in the first.
	// Each binary bit of an integer can only represent 2 states, 0 or 1. However, we need to represent the sum of the `i`-th bit of all integers traversed so far modulo 3. Therefore, we can use two integers `ones` and `twos` to represent it. There are three possible cases:
	// - The `i`-th bit of integer `ones` is 0 and the `i`-th bit of integer `twos` is 0, which means the modulo 3 result is 0;
	// - The `i`-th bit of integer `ones` is 1 and the `i`-th bit of integer `twos` is 0, which means the modulo 3 result is 1;
	// - The `i`-th bit of integer `ones` is 0 and the `i`-th bit of integer `twos` is 1, which means the modulo 3 result is 2.
	ones, twos := 0, 0
	for _, num := range nums {
		ones ^= num &^ twos
		twos ^= num &^ ones
	}

	return ones
}
