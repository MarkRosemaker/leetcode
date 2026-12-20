// Package findthesmallestdivisorgivenathreshold is LeetCode problem 1283, Find the Smallest Divisor Given a Threshold.
//
// Find the smallest divisor for which the sum of the rounded-up quotients of an array is at most threshold.
//
// https://leetcode.com/problems/find-the-smallest-divisor-given-a-threshold/
//
// Given an array of integers nums and an integer threshold, we will choose a positive integer divisor, divide all the array by it, and sum the division's result. Find the smallest divisor such that the result mentioned above is less than or equal to threshold.
//
// Each result of the division is rounded to the nearest integer greater than or equal to that element. (For example: 7/3 = 3 and 10/2 = 5).
//
// The test cases are generated so that there will be an answer.
//
// Constraints:
//
// - 1 <= nums.length <= 5 * 10^4
// - 1 <= nums[i] <= 10^6
// - nums.length <= threshold <= 10^6
package findthesmallestdivisorgivenathreshold

import (
	"math"
	"slices"
)

func smallestDivisor(nums []int, threshold int) int {
	// Approach: Binary search the divisor between 1 and the maximum, checking that the sum of rounded-up quotients is within the threshold.
	isBelowThreshold := func(divisor int) bool {
		sum := 0
		for _, num := range nums {
			sum += int(math.Ceil(float64(num) / float64(divisor)))
		}

		return sum <= threshold
	}

	l, r := 1, slices.Max(nums)
	for l < r {
		if mid := (l + r) / 2; isBelowThreshold(mid) {
			r = mid
		} else {
			l = mid + 1
		}
	}

	return l
}
