package brickwall

import "testing"

func TestLeastBricks(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		wall [][]int
		want int
	}{
		{[][]int{{1, 2, 2, 1}, {3, 1, 2}, {1, 3, 2}, {2, 4}, {3, 1, 2}, {1, 3, 1, 1}}, 2},
		{[][]int{{1}, {1}, {1}}, 3},
	} {
		if got := leastBricks(tc.wall); got != tc.want {
			t.Fatalf("leastBricks(%v) = %v, want %v", tc.wall, got, tc.want)
		}
	}
}
