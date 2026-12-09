package wigglesortii

import (
	"slices"
	"testing"
)

func TestWiggleSort(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums []int
		want []int
	}{
		// [1,4,1,5,1,6] is also accepted.
		{[]int{1, 5, 1, 1, 6, 4}, []int{1, 6, 1, 5, 1, 4}},
		{[]int{1, 3, 2, 2, 3, 1}, []int{2, 3, 1, 3, 1, 2}},
		{[]int{1, 1, 2, 1, 2, 2, 1}, []int{1, 2, 1, 2, 1, 2, 1}},
	} {
		got := slices.Clone(tc.nums)
		if wiggleSort(got); !slices.Equal(got, tc.want) {
			t.Fatalf("wiggleSort(%v) -> %v, want %v", tc.nums, got, tc.want)
		}
	}
}
