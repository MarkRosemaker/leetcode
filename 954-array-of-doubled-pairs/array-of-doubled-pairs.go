// Package arrayofdoubledpairs is LeetCode problem 954, Array of Doubled Pairs.
//
// Determine if an array can be reordered into pairs whose second element is twice the first.
//
// https://leetcode.com/problems/array-of-doubled-pairs/
//
// Given an integer array of even length arr, return true if it is possible to reorder arr such that arr[2 * i + 1] = 2 * arr[2 * i] for every 0 <= i < len(arr) / 2, or false otherwise.
//
// Constraints:
//
// - 2 <= arr.length <= 3 * 10^4
// - arr.length is even.
// - -10^5 <= arr[i] <= 10^5
package arrayofdoubledpairs

import (
	"slices"
)

func canReorderDoubled(arr []int) bool {
	// Approach: Count values, sort the distinct values by absolute value, and pair each value's count off against its double's.
	// Count the frequency of each number in the array.
	freq := map[int]int{}
	for _, num := range arr {
		freq[num]++
	}

	// Collect the unique numbers from the frequency map.
	nums := make([]int, len(freq))
	i := 0
	for num := range freq {
		nums[i] = num
		i++
	}

	// Sort the numbers by their absolute values.
	// This ensures that we process smaller numbers first, which is necessary
	// to correctly pair them with their doubles.
	slices.SortFunc(nums, func(a, b int) int { return abs(a) - abs(b) })

	// Pair each number with its double.
	for _, num := range nums {
		// If there are more occurrences of `num` than `2*num`, we cannot form pairs.
		if freq[num] > freq[2*num] {
			return false
		}

		// Pair `num` with `2*num` as many times as possible.
		freq[2*num] -= freq[num]
	}

	return true
}

func abs(x int) int {
	if x < 0 {
		return -x
	}

	return x
}
