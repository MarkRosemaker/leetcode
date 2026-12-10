// Package mergeintervals is LeetCode problem 56, Merge Intervals.
//
// Merge all overlapping intervals in an array of intervals and return non-overlapping intervals.
//
// https://leetcode.com/problems/merge-intervals/
//
// Given an array of intervals where intervals[i] = [start_i, end_i], merge all overlapping intervals, and return an array of the non-overlapping intervals that cover all the intervals in the input.
//
// Constraints:
//
// - 1 <= intervals.length <= 10^4
// - intervals[i].length == 2
// - 0 <= start_i <= end_i <= 10^4
package mergeintervals

import (
	"slices"
)

const start, end = 0, 1

func merge(intervals [][]int) [][]int {
	// Approach: Sort intervals and merge overlapping intervals by comparing start and end.
	slices.SortFunc(intervals, less)

	out := make([][]int, 0, len(intervals))

	last := intervals[0]
	for _, interval := range intervals[1:] {
		if last[end] < interval[start] {
			// finish with this interval and designate a new "last"
			out = append(out, last)
			last = interval
			continue
		}

		// merge the intervals
		if last[end] < interval[end] {
			last[end] = interval[end]
		} // else interval is contained within last
	}

	out = append(out, last)

	return out
}

func less(a, b []int) int { return a[start] - b[start] }
