// Package nonoverlappingintervals is LeetCode problem 435, Non-overlapping Intervals.
//
// Return the minimum number of intervals you need to remove to make the rest of the intervals non-overlapping.
//
// https://leetcode.com/problems/non-overlapping-intervals/
//
// Given an array of intervals `intervals` where intervals[i] = [start_i, end_i], return the minimum number of intervals you need to remove to make the rest of the intervals non-overlapping.
//
// Note that intervals which only touch at a point are non-overlapping. For example, [1, 2] and [2, 3] are non-overlapping.
//
// Constraints:
//
// - 1 <= intervals.length <= 10^5
// - intervals[i].length == 2
// - -5 * 10^4 <= start_i < end_i <= 5 * 10^4
package nonoverlappingintervals

import (
	"math"
	"slices"
)

const start, end = 0, 1

func eraseOverlapIntervals(intervals [][]int) int {
	// Approach: Sort intervals by end time and iterate to count overlapping intervals.
	// sort the intervals by end increasing
	slices.SortFunc(intervals, func(a, b []int) int { return a[end] - b[end] })

	count := 0
	prevEnd := math.MinInt
	for _, interval := range intervals {
		if prevEnd <= interval[start] { // the next interval starts after the previous
			prevEnd = interval[end]
		} else {
			count++ // remove this interval
		}
	}

	return count
}
