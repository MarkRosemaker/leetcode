package combinationsum

import (
	"slices"
	"testing"
)

func TestCombinationSum(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		candidates []int
		target     int
		want       [][]int
	}{
		// Explanation:
		// 2 and 3 are candidates, and 2 + 2 + 3 = 7. Note that 2 can be used multiple times.
		// 7 is a candidate, and 7 = 7.
		// These are the only two combinations.
		{[]int{2, 3, 6, 7}, 7, [][]int{{2, 2, 3}, {7}}},
		{[]int{2, 3, 5}, 8, [][]int{{2, 2, 2, 2}, {2, 3, 3}, {3, 5}}},
		{[]int{2}, 1, [][]int{}},

		{[]int{7, 3, 2}, 18, [][]int{
			{7, 7, 2, 2},
			{7, 3, 3, 3, 2},
			{7, 3, 2, 2, 2, 2},
			{3, 3, 3, 3, 3, 3},
			{3, 3, 3, 3, 2, 2, 2},
			{3, 3, 2, 2, 2, 2, 2, 2},
			{2, 2, 2, 2, 2, 2, 2, 2, 2},
		}},
	} {
		if got := combinationSum(tc.candidates, tc.target); !slices.EqualFunc(got, tc.want, slices.Equal) {
			t.Fatalf("combinationSum(%v, %v) = %#v, want %v",
				tc.candidates, tc.target, got, tc.want)
		}
	}
}
