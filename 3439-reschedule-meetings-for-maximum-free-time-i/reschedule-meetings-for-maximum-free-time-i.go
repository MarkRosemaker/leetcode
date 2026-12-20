// Package reschedulemeetingsformaximumfreetimei is LeetCode problem 3439, Reschedule Meetings for Maximum Free Time I.
//
// Return the longest free time during an event after moving at most k meetings, keeping their order.
//
// https://leetcode.com/problems/reschedule-meetings-for-maximum-free-time-i/
//
// You are given an integer eventTime denoting the duration of an event, where the event occurs from time t = 0 to time t = eventTime.
//
// You are also given two integer arrays startTime and endTime, each of length n. These represent the start and end time of n non-overlapping meetings, where the i^th meeting occurs during the time [startTime[i], endTime[i]].
//
// You can reschedule at most k meetings by moving their start time while maintaining the same duration, to maximize the longest continuous period of free time during the event.
//
// The relative order of all the meetings should stay the same and they should remain non-overlapping.
//
// Return the maximum amount of free time possible after rearranging the meetings.
//
// Note that the meetings can not be rescheduled to a time outside the event.
//
// Constraints:
//
// - 1 <= eventTime <= 10^9
// - n == startTime.length == endTime.length
// - 2 <= n <= 10^5
// - 1 <= k <= n
// - 0 <= startTime[i] < endTime[i] <= eventTime
// - endTime[i] <= startTime[i + 1] where i lies in the range [0, n - 2].
package reschedulemeetingsformaximumfreetimei

func maxFreeTime(eventTime, k int, startTime, endTime []int) int {
	// Approach: Slide a window over k consecutive meetings and take the space between its neighbours minus the meetings' total duration.
	n := len(startTime)

	// pre-calculate all durations
	durs := make([]int, n)
	for i := range n {
		durs[i] = endTime[i] - startTime[i]
	}

	// in the first iteration, we can move the first k events
	durOfKEvents := 0
	for i := range k {
		durOfKEvents += durs[i]
	}

	res := 0
	for i := range n - k + 1 { // 1 <= k <= n  means 1 <= n-k+1
		// i == index of first event we are moving

		// i+k-1 == index of the last event we are moving
		// e.g. if k == 1, we can only move i
		idxLast := i + k - 1

		dur := eventTime // end time
		if idxLast+1 < n {
			dur = startTime[idxLast+1] // end time is the start time of next event we can't move
		}

		if i > 0 {
			dur -= endTime[i-1]                       // we must start where the previous event ends
			durOfKEvents += durs[idxLast] - durs[i-1] // we can't move i-1 but we can now move k+i-1
		}

		dur -= durOfKEvents

		if res < dur {
			res = dur
		}
	}

	return res
}
