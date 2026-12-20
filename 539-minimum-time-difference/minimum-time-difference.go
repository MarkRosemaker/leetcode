// Package minimumtimedifference is LeetCode problem 539, Minimum Time Difference.
//
// Return the minimum difference in minutes between any two 24-hour clock times.
//
// https://leetcode.com/problems/minimum-time-difference/
//
// Given a list of 24-hour clock time points in "HH:MM" format, return the minimum minutes difference between any two time-points in the list.
//
// Constraints:
//
// - 2 <= timePoints.length <= 2 * 10^4
// - timePoints[i] is in the format "HH:MM".
package minimumtimedifference

import (
	"slices"
	"strconv"
)

const (
	minInHour = 60
	minInDay  = minInHour * 24
)

func findMinDifference(timePoints []string) int {
	// Approach: Mark each time on a minute-of-day array, return 0 on a duplicate, and find the smallest gap between neighbors or around midnight.
	// Construct a timeline with points
	points := [minInDay]int{}
	for _, timePoint := range timePoints {
		hour, _ := strconv.Atoi(timePoint[:2])
		min, _ := strconv.Atoi(timePoint[3:])
		points[hour*minInHour+min]++
	}

	// Find the first point
	idxFirst := slices.IndexFunc(points[:], func(point int) bool { return point > 0 })
	if points[idxFirst] > 1 {
		return 0
	}

	// Consider the truncated timeline points[idxFirst:],
	// set previous to -1 representing idxFirst and loop through points[idxFirst+1:]
	prev := -1
	minDiff := minInDay
	for i, point := range points[idxFirst+1:] {
		// We have no entry for this point
		if point == 0 {
			continue
		}

		// We have two entries for the same point
		if point > 1 {
			return 0
		}

		minDiff = min(minDiff,
			// Distance to previous
			i-prev,
			// Looping around to first element
			minInDay-i-1)
		prev = i
	}

	return minDiff
}
