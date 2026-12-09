package nextpermutation

import (
	"slices"
	"testing"
)

func TestNextPermutation(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums []int
		want []int
	}{
		{[]int{1, 2, 3}, []int{1, 3, 2}},
		{[]int{3, 2, 1}, []int{1, 2, 3}},
		{[]int{1, 1, 5}, []int{1, 5, 1}},
		{[]int{1}, []int{1}},

		{[]int{1, 3, 2}, []int{2, 1, 3}},
		{[]int{2, 3, 1, 3, 3}, []int{2, 3, 3, 1, 3}},
		{[]int{2, 3, 1}, []int{3, 1, 2}},
	} {
		got := slices.Clone(tc.nums)

		if nextPermutation(got); !slices.Equal(got, tc.want) {
			t.Fatalf("nextPermutation(%v) -> %v, want %v", tc.nums, got, tc.want)
		}
	}
}
