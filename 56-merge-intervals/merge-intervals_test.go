package mergeintervals

import (
	"slices"
	"testing"
)

func TestMerge(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		intervals [][]int
		want      [][]int
	}{
		// Since intervals [1,3] and [2,6] overlap, merge them into [1,6].
		{[][]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}}, [][]int{{1, 6}, {8, 10}, {15, 18}}},
		// Intervals [1,4] and [4,5] are considered overlapping.
		{[][]int{{1, 4}, {4, 5}}, [][]int{{1, 5}}},
		{[][]int{{1, 4}, {0, 4}}, [][]int{{0, 4}}},
		{[][]int{{1, 4}, {2, 3}}, [][]int{{1, 4}}},
		{[][]int{{2, 3}, {4, 5}, {6, 7}, {8, 9}, {1, 10}}, [][]int{{1, 10}}},
	} {
		intervals := make([][]int, len(tc.intervals))
		for i, interval := range tc.intervals {
			intervals[i] = slices.Clone(interval)
		}

		if got := merge(intervals); !slices.EqualFunc(got, tc.want, slices.Equal) {
			t.Fatalf("merge(%v) = %v, want %v", tc.intervals, got, tc.want)
		}
	}
}
