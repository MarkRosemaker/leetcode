package setmatrixzeroes

import (
	"slices"
	"testing"
)

func TestSetZeroes(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		matrix [][]int
		want   [][]int
	}{
		{[][]int{
			{1, 1, 1},
			{1, 0, 1},
			{1, 1, 1},
		}, [][]int{
			{1, 0, 1},
			{0, 0, 0},
			{1, 0, 1},
		}},
		{[][]int{
			{0, 1, 2, 0},
			{3, 4, 5, 2},
			{1, 3, 1, 5},
		}, [][]int{
			{0, 0, 0, 0},
			{0, 4, 5, 0},
			{0, 3, 1, 0},
		}},
		{[][]int{
			{0, 1},
		}, [][]int{
			{0, 0},
		}},
	} {
		got := make([][]int, len(tc.matrix))
		for i, row := range tc.matrix {
			got[i] = slices.Clone(row)
		}

		if setZeroes(got); !slices.EqualFunc(got, tc.want, slices.Equal) {
			t.Fatalf("setZeroes(%v) -> %v, want %v", tc.matrix, got, tc.want)
		}
	}
}
