package minimumpathsum

import "testing"

func TestMinPathSum(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		grid [][]int
		want int
	}{
		// Because the path 1 → 3 → 1 → 1 → 1 minimizes the sum.
		{[][]int{{1, 3, 1}, {1, 5, 1}, {4, 2, 1}}, 7},
		{[][]int{{1, 2, 3}, {4, 5, 6}}, 12},
	} {
		if got := minPathSum(tc.grid); got != tc.want {
			t.Fatalf("minPathSum(%v) = %v, want %v", tc.grid, got, tc.want)
		}
	}
}
