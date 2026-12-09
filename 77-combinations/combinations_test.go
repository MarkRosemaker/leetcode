package combinations

import (
	"slices"
	"testing"
)

func TestCombine(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		n    int
		k    int
		want [][]int
	}{
		// Explanation: There are 4 choose 2 = 6 total combinations.
		// Note that combinations are unordered, i.e., [1,2] and [2,1] are considered to be the same combination.
		{4, 2, [][]int{{1, 2}, {1, 3}, {1, 4}, {2, 3}, {2, 4}, {3, 4}}},
		// Explanation: There is 1 choose 1 = 1 total combination.
		{1, 1, [][]int{{1}}},
	} {
		if got := combine(tc.n, tc.k); !slices.EqualFunc(got, tc.want, slices.Equal) {
			t.Fatalf("combine(%v, %v) = %v, want %v", tc.n, tc.k, got, tc.want)
		}
	}
}
