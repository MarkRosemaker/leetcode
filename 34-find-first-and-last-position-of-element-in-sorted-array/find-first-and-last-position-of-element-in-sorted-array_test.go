package findfirstandlastpositionofelementinsortedarray

import (
	"slices"
	"testing"
)

func TestSearchRange(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums   []int
		target int
		want   []int
	}{
		{[]int{5, 7, 7, 8, 8, 10}, 8, []int{3, 4}},
		{[]int{5, 7, 7, 8, 8, 10}, 6, []int{-1, -1}},
		{[]int{}, 0, []int{-1, -1}},

		{[]int{1}, 1, []int{0, 0}},
		{[]int{2, 2}, 2, []int{0, 1}},
		{[]int{1, 2, 3}, 1, []int{0, 0}},
	} {
		if got := searchRange(tc.nums, tc.target); !slices.Equal(got, tc.want) {
			t.Fatalf("searchRange(%v, %v) = %v, want %v", tc.nums, tc.target, got, tc.want)
		}
	}
}
