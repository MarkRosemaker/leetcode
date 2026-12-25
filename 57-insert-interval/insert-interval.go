// Package insertinterval is LeetCode problem 57, Insert Interval.
//
// Insert a new interval into an array of non-overlapping intervals and merge overlapping intervals if necessary.
//
// https://leetcode.com/problems/insert-interval/
//
// You are given an array of non-overlapping intervals `intervals` where intervals[i] = [start_i, end_i] represent the start and the end of the i^th interval and intervals is sorted in ascending order by start_i. You are also given an interval newInterval = [start, end] that represents the start and end of another interval.
//
// Two intervals are considered overlapping if they share at least one point.
//
// Insert newInterval into intervals such that intervals is still sorted in ascending order by start_i and intervals still does not have any overlapping intervals (merge overlapping intervals if necessary).
//
// Return intervals after the insertion.
//
// Note that you don't need to modify intervals in-place. You can make a new array and return it.
//
// Constraints:
//
// - 0 <= intervals.length <= 10^4
// - intervals[i].length == 2
// - 0 <= start_i <= end_i <= 10^5
// - intervals is sorted by start_i in ascending order.
// - newInterval.length == 2
// - 0 <= start <= end <= 10^5
package insertinterval

import (
	"slices"
)

const start, end = 0, 1

func insert(intervals [][]int, newInterval []int) [][]int {
	// Approach: Find the correct position to insert and merge intervals by comparing start and end times.
	i := 0
	for ; i < len(intervals); i++ {
		if newInterval[start] <= intervals[i][end] {
			break
		}
	}

	j := i
	for ; j < len(intervals); j++ {
		if newInterval[end] < intervals[j][start] {
			break
		}
	}

	if i == j {
		// nothing to merge, just insert
		return slices.Insert(intervals, i, newInterval)
	}

	// merge into i-th element
	intervals[i][start] = min(intervals[i][start], newInterval[start])
	intervals[i][end] = max(intervals[j-1][end], newInterval[end])

	if i+1 < j {
		// we merged multiple elements, so we can shift the rest
		copy(intervals[i+1:], intervals[j:])
		intervals = intervals[:len(intervals)-j+i+1]
	}

	return intervals
}
