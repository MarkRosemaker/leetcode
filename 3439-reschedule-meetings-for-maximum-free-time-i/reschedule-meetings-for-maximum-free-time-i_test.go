package reschedulemeetingsformaximumfreetimei

import (
	"testing"
)

func TestMaxFreeTime(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		eventTime int
		k         int
		startTime []int
		endTime   []int
		want      int
	}{
		// Explanation:
		// Reschedule the meeting at [1, 2] to [2, 3], leaving no meetings during the time [0, 2].
		{5, 1, []int{1, 3}, []int{2, 5}, 2},
		// Explanation:
		// Reschedule the meeting at [2, 4] to [1, 3], leaving no meetings during the time [3, 9].
		{10, 1, []int{0, 2, 9}, []int{1, 4, 10}, 6},
		// Explanation:
		// There is no time during the event not occupied by meetings.
		{5, 2, []int{0, 1, 2, 3, 4}, []int{1, 2, 3, 4, 5}, 0},
		// no moving of (18,20) and (20,21) necessary to have meetings during [0, 18]
		{21, 2, []int{18, 20}, []int{20, 21}, 18},
	} {
		if got := maxFreeTime(tc.eventTime, tc.k, tc.startTime, tc.endTime); got != tc.want {
			t.Fatalf("maxFreeTime(%v,%v,%v,%v) = %v, want %v",
				tc.eventTime, tc.k, tc.startTime, tc.endTime, got, tc.want)
		}
	}
}
