// Package maximizesubarraysumafterremovingalloccurrencesofoneelement is LeetCode problem 3410, Maximize Subarray Sum After Removing All Occurrences of One Element.
//
// Return the maximum subarray sum after removing all occurrences of at most one value.
//
// https://leetcode.com/problems/maximize-subarray-sum-after-removing-all-occurrences-of-one-element/
//
// You are given an integer array nums.
//
// You can do the following operation on the array at most once:
//
// - Choose any integer x such that nums remains non-empty on removing all occurrences of x.
// - Remove all occurrences of x from the array.
//
// Return the maximum subarray sum across all possible resulting arrays.
//
// Constraints:
//
// - 1 <= nums.length <= 10^5
// - -10^6 <= nums[i] <= 10^6
package maximizesubarraysumafterremovingalloccurrencesofoneelement

import (
	"math"
	"slices"
)

const (
	maxLength               = 1e5
	minVal                  = -1e6
	lowestPossibleSum int64 = minVal * maxLength
)

func maxSubarraySum(nums []int) int64 {
	// Approach: Run a Kadane-style pass from each end, remembering per value the best sum with its occurrences removed, and combine both sides.
	var (
		// initialize maximum sum to the lowest possible sum
		// (but not math.MinInt as to not get a buffer underflow)
		maxSum = lowestPossibleSum
		// create map to keep track of the last occurrence of each element
		lastOccurrence = map[int]int64{}
		// keep track of the current sum
		currentSum int64
	)

	// function to update the current maximum subarray sum
	// when a new element is added to the subarray
	update := func(x int) int64 {
		// store the previous max sum
		previousMax := maxSum
		// update the current max sum including the new element
		maxSum = max(maxSum, 0) + int64(x)

		// if the element has been seen before, consider removing it
		if lastSum, ok := lastOccurrence[x]; ok {
			// update the result to consider the case where x is removed
			previousMax = max(previousMax, lastSum+currentSum)
		}

		// update the current sum with the new element
		currentSum += int64(x)
		// update the last occurrence of the element
		lastOccurrence[x] = previousMax - currentSum

		return previousMax
	}

	prefixMax := make([]int64, len(nums))
	for i, x := range nums {
		prefixMax[i] = update(x)
	}

	// reset values
	res := int64(math.MinInt64)
	maxSum = lowestPossibleSum

	clear(lastOccurrence)

	// iterate over the array from the end to calculate suffix max subarray sums
	for i, x := range slices.Backward(nums) {
		suffixMax := update(x)

		// update the answer with the maximum of different possible cases
		res = max(res, maxSum, prefixMax[i]+suffixMax, prefixMax[i], suffixMax)
	}

	return res
}
