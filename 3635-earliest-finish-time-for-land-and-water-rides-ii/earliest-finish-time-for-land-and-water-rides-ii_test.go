package earliestfinishtimeforlandandwaterridesii

import (
	"testing"
)

func TestEarliestFinishTime(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		landStartTime  []int
		landDuration   []int
		waterStartTime []int
		waterDuration  []int
		want           int
	}{
		// Plan A (land ride 0 → water ride 0):
		// Start land ride 0 at time landStartTime[0] = 2. Finish at 2 + landDuration[0] = 6.
		// Water ride 0 opens at time waterStartTime[0] = 6. Start immediately at 6, finish at 6 + waterDuration[0] = 9.
		// Plan B (water ride 0 → land ride 1):
		// Start water ride 0 at time waterStartTime[0] = 6. Finish at 6 + waterDuration[0] = 9.
		// Land ride 1 opens at landStartTime[1] = 8. Start at time 9, finish at 9 + landDuration[1] = 10.
		// Plan C (land ride 1 → water ride 0):
		// Start land ride 1 at time landStartTime[1] = 8. Finish at 8 + landDuration[1] = 9.
		// Water ride 0 opened at waterStartTime[0] = 6. Start at time 9, finish at 9 + waterDuration[0] = 12.
		// Plan D (water ride 0 → land ride 0):
		// Start water ride 0 at time waterStartTime[0] = 6. Finish at 6 + waterDuration[0] = 9.
		// Land ride 0 opened at landStartTime[0] = 2. Start at time 9, finish at 9 + landDuration[0] = 13.
		// Plan A gives the earliest finish time of 9.
		{[]int{2, 8}, []int{4, 1}, []int{6}, []int{3}, 9},
		// Plan A (water ride 0 → land ride 0):
		// Start water ride 0 at time waterStartTime[0] = 1. Finish at 1 + waterDuration[0] = 11.
		// Land ride 0 opened at landStartTime[0] = 5. Start immediately at 11 and finish at 11 + landDuration[0] = 14.
		// Plan B (land ride 0 → water ride 0):
		// Start land ride 0 at time landStartTime[0] = 5. Finish at 5 + landDuration[0] = 8.
		// Water ride 0 opened at waterStartTime[0] = 1. Start immediately at 8 and finish at 8 + waterDuration[0] = 18.
		// Plan A provides the earliest finish time of 14.​​​​​​​
		{[]int{5}, []int{3}, []int{1}, []int{10}, 14},

		{[]int{66, 41}, []int{34, 37}, []int{99, 17}, []int{59, 16}, 78},
		{[]int{4, 91}, []int{23, 95}, []int{20, 40, 87}, []int{14, 9, 58}, 41},
	} {
		if got := earliestFinishTime(
			tc.landStartTime, tc.landDuration,
			tc.waterStartTime, tc.waterDuration,
		); got != tc.want {
			t.Fatalf("earliestFinishTime(%v, %v, %v, %v) = %v, want %v",
				tc.landStartTime, tc.landDuration,
				tc.waterStartTime, tc.waterDuration,
				got, tc.want)
		}
	}
}
