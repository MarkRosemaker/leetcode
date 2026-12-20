// Package kthlargestelementinanarray is LeetCode problem 215, Kth Largest Element in an Array.
//
// Return the kth largest element in an array.
//
// https://leetcode.com/problems/kth-largest-element-in-an-array/
//
// Given an integer array nums and an integer k, return the k^th largest element in the array.
//
// Note that it is the k^th largest element in the sorted order, not the k^th distinct element.
//
// Can you solve it without sorting?
//
// Constraints:
//
// - 1 <= k <= nums.length <= 10^5
// - -10^4 <= nums[i] <= 10^4
package kthlargestelementinanarray

import "math"

func findKthLargest(nums []int, k int) int {
	// Approach: Count each value in a map, then step down from the maximum, subtracting counts until k is used up.
	//  O(n) with n == nums.length; 16ms, 12.86MB

	// count how many numbers of the same value exist
	count := make(map[int]int, len(nums))
	// record the maximum number
	max := math.MinInt

	// O(n)
	for _, n := range nums {
		count[n]++

		if n > max {
			// we found a new maximum
			max = n
		}
	}

	// O(1) because the values of the numbers are bounded
	for n := max; ; n-- {
		if k -= count[n]; k < 1 {
			return n
		}
	}
}
