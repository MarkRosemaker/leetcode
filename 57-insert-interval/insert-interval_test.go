package insertinterval

import (
	"slices"
	"testing"
)

func TestInsert(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		intervals   [][]int
		newInterval []int
		want        [][]int
	}{
		{[][]int{{1, 3}, {6, 9}}, []int{2, 5}, [][]int{{1, 5}, {6, 9}}},
		// Because the new interval `[4,8]` overlaps with `[3,5],[6,7],[8,10]`.
		{[][]int{{1, 2}, {3, 5}, {6, 7}, {8, 10}, {12, 16}}, []int{4, 8}, [][]int{{1, 2}, {3, 10}, {12, 16}}},
		{[][]int{}, []int{5, 7}, [][]int{{5, 7}}},
		{[][]int{{1, 5}}, []int{2, 3}, [][]int{{1, 5}}},
		{[][]int{{1, 5}}, []int{2, 7}, [][]int{{1, 7}}},
		{[][]int{{1, 5}}, []int{5, 7}, [][]int{{1, 7}}},
	} {
		intervals := make([][]int, len(tc.intervals))
		for i, v := range tc.intervals {
			intervals[i] = slices.Clone(v)
		}

		if got := insert(intervals, tc.newInterval); !slices.
			EqualFunc(got, tc.want, slices.Equal) {
			t.Fatalf("insert(%v, %v) = %v, want %v", tc.intervals, tc.newInterval, got, tc.want)
		}
	}
}
