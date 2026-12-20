// Package maximumvalueofconcatenatedbinarysegments is LeetCode problem 3897, Maximum Value of Concatenated Binary Segments.
//
// Return the maximum value of the binary string formed by concatenating segments of 1's and 0's in any order.
//
// https://leetcode.com/problems/maximum-value-of-concatenated-binary-segments/
//
// You are given two integer arrays nums1 and nums0, each of size n.
//
// - nums1[i] represents the number of '1's in the i^th segment.
// - nums0[i] represents the number of '0's in the i^th segment.
//
// For each index i, construct a binary segment consisting of:
//
// - nums1[i] occurrences of '1' followed by
// - nums0[i] occurrences of '0'.
//
// You may rearrange the order of these segments in any way. After rearranging, concatenate all segments to form a single binary string.
//
// Return the maximum possible integer value of the concatenated binary string.
//
// Since the result can be very large, return the answer modulo 10^9 + 7.
//
// Constraints:
//
// - 1 <= n == nums1.length == nums0.length <= 10^5
// - 0 <= nums1[i], nums0[i] <= 10^4
// - nums1[i] + nums0[i] > 0
// - The total sum of all elements in nums1 and nums0 does not exceed 2 * 10^5.
package maximumvalueofconcatenatedbinarysegments

import (
	"slices"
)

const divisor = 1e9 + 7

const ones, zeros = 0, 1

func maxValue(nums1, nums0 []int) int {
	// Approach: Sort segments with zero-free ones first, then by more ones and fewer zeros, and build the binary value bit by bit modulo 1e9+7.
	n := len(nums1)
	segments := make([][2]int, n)
	for i := range n {
		segments[i] = [2]int{nums1[i], nums0[i]}
	}

	slices.SortFunc(segments, func(a, b [2]int) int {
		// if either segment has no zeroes, it should be in the front
		if b[zeros] == 0 {
			return 1
		} else if a[zeros] == 0 {
			return -1
		}

		if b[ones] == a[ones] {
			// first the segment with less zeros
			// (then the ones of the others are further to the left)
			return a[zeros] - b[zeros]
		}

		return b[ones] - a[ones]
	})

	res := 0
	for _, segment := range segments {
		for range segment[ones] {
			res <<= 1
			res++
			res %= divisor
		}

		for range segment[zeros] {
			res <<= 1
			res %= divisor
		}
	}

	return res
}
