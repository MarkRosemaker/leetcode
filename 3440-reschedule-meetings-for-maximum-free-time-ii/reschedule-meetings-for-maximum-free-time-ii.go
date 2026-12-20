// Package reschedulemeetingsformaximumfreetimeii is LeetCode problem 3440, Reschedule Meetings for Maximum Free Time II.
//
// Return the longest free time during an event after moving at most one meeting anywhere.
//
// https://leetcode.com/problems/reschedule-meetings-for-maximum-free-time-ii/
//
// You are given an integer eventTime denoting the duration of an event. You are also given two integer arrays startTime and endTime, each of length n.
//
// These represent the start and end times of n non-overlapping meetings that occur during the event between time t = 0 and time t = eventTime, where the i^th meeting occurs during the time [startTime[i], endTime[i]].
//
// You can reschedule at most one meeting by moving its start time while maintaining the same duration, such that the meetings remain non-overlapping, to maximize the longest continuous period of free time during the event.
//
// Return the maximum amount of free time possible after rearranging the meetings.
//
// Note that the meetings can not be rescheduled to a time outside the event and they should remain non-overlapping.
//
// Note: In this version, it is valid for the relative ordering of the meetings to change after rescheduling one meeting.
//
// Constraints:
//
// - 1 <= eventTime <= 10^9
// - n == startTime.length == endTime.length
// - 2 <= n <= 10^5
// - 0 <= startTime[i] < endTime[i] <= eventTime
// - endTime[i] <= startTime[i + 1] where i lies in the range [0, n - 2].
package reschedulemeetingsformaximumfreetimeii

func maxFreeTime(eventTime int, startTime, endTime []int) int {
	// Approach: Use prefix and suffix maxima of the gaps to tell whether each meeting fits elsewhere, freeing its whole slot, or only shifts in it.
	n := len(startTime)

	gaps := make([]int, n+1)
	maxGapBefore := make([]int, n+1)

	// gap between 0 and the start time
	gaps[0] = startTime[0]

	// before event 0 there is no gap
	maxGapBefore[0] = 0

	// before event 1 there is the gap between 0 and the first start time
	maxGapBefore[1] = startTime[0]

	for i := range n - 1 {
		// gap between the end of the event and the next one
		gaps[i+1] = startTime[i+1] - endTime[i]
		maxGapBefore[i+2] = max(maxGapBefore[i+1], gaps[i+1])
	}

	// gap after the last event
	gaps[n] = eventTime - endTime[n-1]

	maxGapAfter := make([]int, n)
	maxGap := gaps[n]

	maxGapAfter[n-2] = maxGap
	for i := range n - 1 {
		maxGap = max(maxGapAfter[n-i-1], gaps[n-i])
		maxGapAfter[n-i-2] = maxGap
	}

	res := 0
	for i := range n {
		dur := eventTime // end time
		if i+1 < n {
			dur = startTime[i+1] // end time is the start time of next event
		}

		if i > 0 {
			dur -= endTime[i-1] // we must start where the previous event ends
		}

		eventDur := endTime[i] - startTime[i]
		if eventDur > max(maxGapBefore[i], maxGapAfter[i]) {
			// we cannot move event elsewhere, so it has to be within this time frame
			dur -= eventDur
		}

		if res < dur {
			res = dur
		}
	}

	return res
}
