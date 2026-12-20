package removeduplicatesfromsortedarray

import (
	"slices"
	"testing"
)

func TestRemoveDuplicates(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums []int
		want []int
	}{
		// Explanation: Your function should return k = 2, with the first two elements of nums being 1 and 2 respectively.
		// It does not matter what you leave beyond the returned k (hence they are underscores).
		{[]int{1, 1, 2}, []int{1, 2}},
		// Explanation: Your function should return k = 5, with the first five elements of nums being 0, 1, 2, 3, and 4 respectively.
		// It does not matter what you leave beyond the returned k (hence they are underscores).
		{[]int{0, 0, 1, 1, 1, 2, 2, 3, 3, 4}, []int{0, 1, 2, 3, 4}},
		{[]int{7}, []int{7}},
		{[]int{-3, -3, -3}, []int{-3}},
		{[]int{1, 2, 3}, []int{1, 2, 3}},
	} {
		got := slices.Clone(tc.nums)

		k := removeDuplicates(got)
		if !slices.Equal(got[:k], tc.want) {
			t.Errorf("removeDuplicates(%v) = %v, nums: %v, want %v", tc.nums, k, got[:k], tc.want)
		}
	}
}
