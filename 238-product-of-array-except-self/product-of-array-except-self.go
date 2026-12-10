// Package productofarrayexceptself is LeetCode problem 238, Product of Array Except Self.
//
// Return an array answer such that answer[i] is equal to the product of all the elements of nums except nums[i].
//
// https://leetcode.com/problems/product-of-array-except-self/
//
// Given an integer array nums, return an array answer such that answer[i] is equal to the product of all the elements of nums except nums[i].
//
// The product of any prefix or suffix of nums is guaranteed to fit in a 32-bit integer.
//
// You must write an algorithm that runs in O(n) time and without using the division operation.
//
// Constraints:
//
// - 2 <= nums.length <= 10^5
// - -30 <= nums[i] <= 30
// - The input is generated such that answer[i] is guaranteed to fit in a 32-bit integer.
//
// Follow up: Can you solve the problem in O(1) extra space complexity? (The output array does not count as extra space for space complexity analysis.)
package productofarrayexceptself

import (
	"slices"
)

func productExceptSelf(nums []int) []int {
	// Approach: Use two passes to calculate the product of elements except self, one pass for the left product and one for the right product.
	result := make([]int, len(nums))

	result[0] = 1
	for i := 1; i < len(nums); i++ {
		result[i] = result[i-1] * nums[i-1]
	}

	right := 1
	for i, num := range slices.Backward(nums) {
		result[i] *= right
		right *= num
	}

	return result
}
