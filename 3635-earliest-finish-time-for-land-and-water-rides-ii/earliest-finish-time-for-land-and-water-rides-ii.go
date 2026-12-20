// Package earliestfinishtimeforlandandwaterridesii is LeetCode problem 3635, Earliest Finish Time for Land and Water Rides II.
//
// Return the earliest time a tourist can finish one land ride and one water ride, for large inputs.
//
// https://leetcode.com/problems/earliest-finish-time-for-land-and-water-rides-ii/
//
// You are given two categories of theme park attractions: land rides and water rides.
//
// - Land rides
//   - landStartTime[i] – the earliest time the i^th land ride can be boarded.
//   - landDuration[i] – how long the i^th land ride lasts.
//
// - Water rides
//   - waterStartTime[j] – the earliest time the j^th water ride can be boarded.
//   - waterDuration[j] – how long the j^th water ride lasts.
//
// A tourist must experience exactly one ride from each category, in either order.
//
// - A ride may be started at its opening time or any later moment.
// - If a ride is started at time t, it finishes at time t + duration.
// - Immediately after finishing one ride the tourist may board the other (if it is already open) or wait until it opens.
//
// Return the earliest possible time at which the tourist can finish both rides.
//
// Constraints:
//
// - 1 <= n, m <= 5 * 10^4
// - landStartTime.length == landDuration.length == n
// - waterStartTime.length == waterDuration.length == m
// - 1 <= landStartTime[i], landDuration[i], waterStartTime[j], waterDuration[j] <= 10^5
package earliestfinishtimeforlandandwaterridesii

import (
	"math"
)

func earliestFinishTime(
	landStartTime, landDuration []int,
	waterStartTime, waterDuration []int,
) int {
	// Approach: Try both ride orders, taking the earliest finish in the first category and then the best finish over the second category.
	// Return the minimum finish time from both orders
	return min(
		// Try land ride first, then water ride
		solve(landStartTime, landDuration, waterStartTime, waterDuration),
		// Try water ride first, then land ride
		solve(waterStartTime, waterDuration, landStartTime, landDuration),
	)
}

// solve calculates the earliest finish time for doing one ride from the first category
// and then one ride from the second category.
func solve(startTime, duration, otherStartTime, otherDuration []int) int {
	// Find the earliest possible finish time for any ride in the first category
	minEnd := math.MaxInt
	for i, start := range startTime {
		// start + duration[i] is the finish time if starting at start
		minEnd = min(minEnd, start+duration[i])
	}

	// For each ride in the second category, calculate the earliest finish time
	res := math.MaxInt
	for i, otherStart := range otherStartTime {
		// The tourist can start the second ride at max(otherStart, minEnd)
		// (either when it opens, or after finishing the first ride)
		// The finish time is start time + duration
		res = min(res, max(otherStart, minEnd)+otherDuration[i])
	}

	return res
}
