// Package missingnumber is LeetCode problem 268, Missing Number.
//
// Return the only number in the range [0, n] that is missing from the array nums.
//
// https://leetcode.com/problems/missing-number/
//
// Given an array nums containing n distinct numbers in the range [0, n], return the only number in the range that is missing from the array.
//
// Constraints:
//
// - n == nums.length
// - 1 <= n <= 10^4
// - 0 <= nums[i] <= n
// - All the numbers of nums are unique.
//
// Follow up: Could you implement a solution using only O(1) extra space complexity and O(n) runtime complexity?
package missingnumber

func missingNumber(nums []int) int {
	// Approach: Use Gauss summation to find the expected sum of numbers from 0 to n and subtract the actual sum to find the missing number.
	n := len(nums)

	// Gauß summation
	gaussSum := n * (n + 1) / 2

	// calculate the actual sum, which does not include the missing number
	sum := 0
	for _, num := range nums {
		sum += num
	}

	return gaussSum - sum
}
