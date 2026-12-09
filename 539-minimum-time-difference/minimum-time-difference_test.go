package minimumtimedifference

import "testing"

func TestFindMinDifference(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		timePoints []string
		want       int
	}{
		{[]string{"23:59", "00:00"}, 1},
		{[]string{"00:00", "23:59", "00:00"}, 0},

		{[]string{"01:01", "02:01", "03:00"}, 59},
		{[]string{"02:39", "10:26", "21:43"}, 296},
		{[]string{"01:01", "02:01"}, 60},
		{[]string{"01:39", "01:39", "07:20", "11:54", "00:46"}, 0},
	} {
		if got := findMinDifference(tc.timePoints); got != tc.want {
			t.Fatalf("findMinDifference(%v) = %v, want %v", tc.timePoints, got, tc.want)
		}
	}
}
