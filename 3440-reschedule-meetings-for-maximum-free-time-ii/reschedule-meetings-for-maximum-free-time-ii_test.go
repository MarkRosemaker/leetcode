package reschedulemeetingsformaximumfreetimeii

import (
	"testing"
)

func TestMaxFreeTime(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		eventTime int
		startTime []int
		endTime   []int
		want      int
	}{
		// Explanation:
		// Reschedule the meeting at [1, 2] to [2, 3], leaving no meetings during the time [0, 2].
		{5, []int{1, 3}, []int{2, 5}, 2},
		// Explanation:
		// Reschedule the meeting at [0, 1] to [8, 9], leaving no meetings during the time [0, 7].
		{10, []int{0, 7, 9}, []int{1, 8, 10}, 7},
		// Explanation:
		// Reschedule the meeting at [3, 4] to [8, 9], leaving no meetings during the time [1, 7].
		{10, []int{0, 3, 7, 9}, []int{1, 4, 8, 10}, 6},
		// Explanation:
		// There is no time during the event not occupied by meetings.
		{5, []int{0, 1, 2, 3, 4}, []int{1, 2, 3, 4, 5}, 0},
		{34, []int{0, 17}, []int{14, 19}, 18},
	} {
		if got := maxFreeTime(tc.eventTime, tc.startTime, tc.endTime); got != tc.want {
			t.Fatalf("maxFreeTime(%v,%v,%v) = %v, want %v",
				tc.eventTime, tc.startTime, tc.endTime, got, tc.want)
		}
	}
}
