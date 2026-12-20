// Package thekstrongestvaluesinanarray is LeetCode problem 1471, The k Strongest Values in an Array.
//
// Return the k strongest values of an array, measured by their distance from its median.
//
// https://leetcode.com/problems/the-k-strongest-values-in-an-array/
//
// Given an array of integers arr and an integer k.
//
// A value arr[i] is said to be stronger than a value arr[j] if |arr[i] - m| > |arr[j] - m| where m is the centre of the array.
// If |arr[i] - m| == |arr[j] - m|, then arr[i] is said to be stronger than arr[j] if arr[i] > arr[j].
//
// Return a list of the strongest k values in the array. Return the answer in any arbitrary order.
//
// The centre is the middle value in an ordered integer list. More formally, if the length of the list is n, the centre is the element in position ((n - 1) / 2) in the sorted list (0-indexed).
//
// - For arr = [6, -3, 7, 2, 11], n = 5 and the centre is obtained by sorting the array arr = [-3, 2, 6, 7, 11] and the centre is arr[m] where m = ((5 - 1) / 2) = 2. The centre is 6.
// - For arr = [-7, 22, 17, 3], n = 4 and the centre is obtained by sorting the array arr = [-7, 3, 17, 22] and the centre is arr[m] where m = ((4 - 1) / 2) = 1. The centre is 3.
//
// Constraints:
//
// - 1 <= arr.length <= 10^5
// - -10^5 <= arr[i] <= 10^5
// - 1 <= k <= arr.length
package thekstrongestvaluesinanarray

import (
	"slices"
)

func getStrongest(arr []int, k int) []int {
	// Approach: Sort to find the median, then use two pointers from both ends to pick the k values farthest from it.
	// Sort the array to easily find the median and compare strengths
	slices.Sort(arr)

	// Find the median value (centre of the array)
	m := arr[(len(arr)-1)/2]

	ans := make([]int, k) // Result slice to store the k strongest values
	l := 0                // Left pointer (start of array)
	r := len(arr) - 1     // Right pointer (end of array)

	// Select k strongest values
	for i := range k {
		// Compare the "strength" of arr[l] and arr[r] relative to the median
		if m-arr[l] > arr[r]-m {
			// arr[l] is stronger, add it and move left pointer
			ans[i] = arr[l]
			l++
		} else {
			// arr[r] is stronger or the strengths are equal,
			// add it and move right pointer
			ans[i] = arr[r]
			r--
		}
	}

	return ans
}
