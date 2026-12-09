package spiralmatrix

import (
	"slices"
	"testing"
)

func TestSpiralOrder(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		matrix [][]int
		want   []int
	}{
		{[][]int{
			{1, 2, 3},
			{4, 5, 6},
			{7, 8, 9},
		}, []int{1, 2, 3, 6, 9, 8, 7, 4, 5}},
		{[][]int{
			{1, 2, 3, 4},
			{5, 6, 7, 8},
			{9, 10, 11, 12},
		}, []int{1, 2, 3, 4, 8, 12, 11, 10, 9, 5, 6, 7}},

		{[][]int{
			{1, 2},
			{3, 4},
		}, []int{1, 2, 4, 3}},
		{[][]int{
			{1},
		}, []int{1}},
		{[][]int{
			{1, 2},
		}, []int{1, 2}},
	} {
		if got := spiralOrder(tc.matrix); !slices.Equal(got, tc.want) {
			t.Fatalf("spiralOrder(%v) = %v, want %v", tc.matrix, got, tc.want)
		}
	}
}
