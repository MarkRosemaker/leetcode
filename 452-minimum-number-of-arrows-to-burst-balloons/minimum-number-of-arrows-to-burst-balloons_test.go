package minimumnumberofarrowstoburstballoons

import "testing"

func TestFindMinArrowShots(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		points [][]int
		want   int
	}{
		// One way is to shoot one arrow for example at x = 6 (bursting the balloons [2,8] and [1,6]) and another arrow at x = 11 (bursting the other two balloons).
		{[][]int{{10, 16}, {2, 8}, {1, 6}, {7, 12}}, 2},
		{[][]int{{1, 2}, {3, 4}, {5, 6}, {7, 8}}, 4},
		{[][]int{{1, 2}, {2, 3}, {3, 4}, {4, 5}}, 2},

		{[][]int{{3, 9}, {7, 12}, {3, 8}, {6, 8}, {9, 10}, {2, 9}, {0, 9}, {3, 9}, {0, 6}, {2, 8}}, 2},
	} {
		if got := findMinArrowShots(tc.points); got != tc.want {
			t.Fatalf("findMinArrowShots(%v) = %v, want %v", tc.points, got, tc.want)
		}
	}
}
