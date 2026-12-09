package closestequalelementqueries

import (
	"slices"
	"testing"
)

func TestSolveQueries(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums    []int
		queries []int
		want    []int
	}{
		// Query 0: The element at queries[0] = 0 is nums[0] = 1. The nearest index with the same value is 2, and the distance between them is 2.
		// Query 1: The element at queries[1] = 3 is nums[3] = 4. No other index contains 4, so the result is -1.
		// Query 2: The element at queries[2] = 5 is nums[5] = 3. The nearest index with the same value is 1, and the distance between them is 3 (following the circular path: 5 -> 6 -> 0 -> 1).
		{
			[]int{1, 3, 1, 4, 1, 3, 2},
			[]int{0, 3, 5},
			[]int{2, -1, 3},
		},
		// Each value in nums is unique, so no index shares the same value as the queried element. This results in -1 for all queries.
		{
			[]int{1, 2, 3, 4},
			[]int{0, 1, 2, 3},
			[]int{-1, -1, -1, -1},
		},
		{
			[]int{4, 9, 14, 9},
			[]int{1, 0, 2},
			[]int{2, -1, -1},
		},
		{
			[]int{2, 10, 20, 20, 20},
			[]int{1, 4, 2},
			[]int{-1, 1, 1},
		},
	} {
		if got := solveQueries(tc.nums, tc.queries); !slices.Equal(got, tc.want) {
			t.Fatalf("solveQueries(%v, %v) = %v, want %v", tc.nums, tc.queries, got, tc.want)
		}
	}
}
