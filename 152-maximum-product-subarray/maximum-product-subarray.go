// Package maximumproductsubarray is LeetCode problem 152, Maximum Product Subarray.
//
// Find a subarray that has the largest product and return the product.
//
// https://leetcode.com/problems/maximum-product-subarray/
//
// Given an integer array nums, find a subarray that has the largest product, and return the product.
//
// The test cases are generated so that the answer will fit in a 32-bit integer.
//
// Note that the product of an array with a single element is the value of that element.
//
// Constraints:
//
// - 1 <= nums.length <= 2 * 10^4
// - -10 <= nums[i] <= 10
// - The product of any subarray of nums is guaranteed to fit in a 32-bit integer.
package maximumproductsubarray

func maxProduct(nums []int) int {
	// Approach: Track the minimum and maximum product up to each element to handle negative numbers.
	minP, maxP, res := nums[0], nums[0], nums[0]
	for _, num := range nums[1:] {
		minP, maxP = min(num, min(num*minP, num*maxP)),
			max(num, max(num*minP, num*maxP))
		res = max(res, maxP)
	}

	return res
}
