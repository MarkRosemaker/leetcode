package maximumnonnegativeproductinamatrix

import "testing"

func TestMaxProductPath(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		grid [][]int
		want int
	}{
		// Explanation: It is not possible to get non-negative product in the path from (0, 0) to (2, 2), so return -1.
		{[][]int{
			{-1, -2, -3},
			{-2, -3, -3},
			{-3, -3, -2},
		}, -1},
		// Explanation: Maximum non-negative product is shown (1 * 1 * -2 * -4 * 1 = 8).
		{[][]int{
			{1, -2, 1},
			{1, -2, 1},
			{3, -4, 1},
		}, 8},
		// Explanation: Maximum non-negative product is shown (1 * 0 * -4 = 0).
		{[][]int{
			{1, 3},
			{0, -4},
		}, 0},

		{[][]int{
			{2, 1, 3, 0, -3, 3, -4, 4, 0, -4},
			{-4, -3, 2, 2, 3, -3, 1, -1, 1, -2},
			{-2, 0, -4, 2, 4, -3, -4, -1, 3, 4},
			{-1, 0, 1, 0, -3, 3, -2, -3, 1, 0},
			{0, -1, -2, 0, -3, -4, 0, 3, -2, -2},
			{-4, -2, 0, -1, 0, -3, 0, 4, 0, -3},
			{-3, -4, 2, 1, 0, -4, 2, -4, -1, -3},
			{3, -2, 0, -4, 1, 0, 1, -3, -1, -1},
			{3, -4, 0, 2, 0, -2, 2, -4, -2, 4},
			{0, 4, 0, -3, -4, 3, 3, -1, -2, -2},
		}, 19215865},
		{[][]int{
			{1, 0, -1, -3},
			{-4, -1, -4, -4},
			{4, 3, 0, 1},
			{4, -2, -2, 1},
			{1, 3, -4, 3},
		}, 3072},
	} {
		if got := maxProductPath(tc.grid); got != tc.want {
			t.Fatalf("maxProductPath(%v) = %v, want %v", tc.grid, got, tc.want)
		}
	}
}
