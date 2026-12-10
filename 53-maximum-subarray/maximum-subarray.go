// Package maximumsubarray is LeetCode problem 53, Maximum Subarray.
//
// Find the subarray with the largest sum in an integer array.
//
// https://leetcode.com/problems/maximum-subarray/
//
// Given an integer array nums, find the subarray with the largest sum, and return its sum.
//
// Constraints:
//
// - 1 <= nums.length <= 10^5
// - -10^4 <= nums[i] <= 10^4
//
// Follow up: If you have figured out the O(n) solution, try coding another solution using the divide and conquer approach, which is more subtle.
package maximumsubarray

import (
	"math"
	"slices"
)

func maxSubArray(nums []int) int {
	// Approach: Use Kadane's algorithm to keep track of the maximum subarray sum.
	sum := nums[0]
	maxSum := sum

	for i := 1; i < len(nums); i++ {
		// add the number to the sum
		sum += nums[i]

		// start summing up a new subarray
		if sum < nums[i] {
			sum = nums[i]
		}

		// keep track of the largest sum encountered
		if maxSum < sum {
			maxSum = sum
		}
	}

	return maxSum
}

func maxSubArray2(nums []int) int {
	return divideAndConquer(nums, 0, len(nums)-1)
}

// Time: O(logn) * O(n) = O(nlogn)
// (Multiplied by O(n) because of maxCrossingSubarray(...))
// Space: O(logn).
func divideAndConquer(nums []int, left, right int) int {
	if left == right {
		return nums[left]
	}

	mid := (left + right) / 2

	// Recursivity (but divide and conquer)
	// mean time and space complexity = O(logn)
	return max(
		// left max
		divideAndConquer(nums, left, mid),
		// right max
		divideAndConquer(nums, mid+1, right),
		// cross max
		maxCrossingSubarray(nums, left, mid, right),
	)
}

// Time: O(2n/2) = O(n).
func maxCrossingSubarray(nums []int, left, mid, right int) int {
	// Time: O(n/2)
	leftSum, sum := math.MinInt, 0
	for _, num := range slices.Backward(nums[left : mid+1]) {
		sum += num
		leftSum = max(leftSum, sum)
	}

	// Time: O(n/2)
	rightSum, sum := math.MinInt, 0
	for _, num := range nums[mid+1 : right+1] {
		sum += num
		rightSum = max(rightSum, sum)
	}

	return leftSum + rightSum
}
