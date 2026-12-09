package triangle

import "testing"

func TestMinimumTotal(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		triangle [][]int
		want     int
	}{
		// The triangle looks like:
		//    2
		//   3 4
		//  6 5 7
		// 4 1 8 3
		// The minimum path sum from top to bottom is 2 + 3 + 5 + 1 = 11 (underlined above).
		{[][]int{{2}, {3, 4}, {6, 5, 7}, {4, 1, 8, 3}}, 11},
		{[][]int{{-10}}, -10},
		{[][]int{{-1}, {-2, -3}}, -4},
	} {
		if got := minimumTotal(tc.triangle); got != tc.want {
			t.Fatalf("minimumTotal(%v) = %v, want %v", tc.triangle, got, tc.want)
		}
	}
}
