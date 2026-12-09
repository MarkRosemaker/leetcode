package searcha2dmatrix

import "testing"

func TestSearchMatrix(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		matrix [][]int
		target int
		want   bool
	}{
		{[][]int{
			{1, 3, 5, 7},
			{10, 11, 16, 20},
			{23, 30, 34, 60},
		}, 3, true},
		{[][]int{
			{1, 3, 5, 7},
			{10, 11, 16, 20},
			{23, 30, 34, 60},
		}, 13, false},

		{[][]int{
			{1},
		}, 1, true},
		{[][]int{
			{1, 2, 3},
		}, 1, true},
	} {
		if got := searchMatrix(tc.matrix, tc.target); got != tc.want {
			t.Fatalf("searchMatrix(%v, %v) = %v, want %v", tc.matrix, tc.target, got, tc.want)
		}
	}
}
