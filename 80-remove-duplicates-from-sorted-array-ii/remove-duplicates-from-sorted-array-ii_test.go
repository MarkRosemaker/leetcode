package removeduplicatesfromsortedarrayii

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
		// Explanation: Your function should return k = 5, with the first five elements of nums being 1, 1, 2, 2 and 3 respectively.
		// It does not matter what you leave beyond the returned k (hence they are underscores).
		{[]int{1, 1, 1, 2, 2, 3}, []int{1, 1, 2, 2, 3}},
		// Explanation: Your function should return k = 7, with the first seven elements of nums being 0, 0, 1, 1, 2, 3 and 3 respectively.
		// It does not matter what you leave beyond the returned k (hence they are underscores).
		{[]int{0, 0, 1, 1, 1, 1, 2, 3, 3}, []int{0, 0, 1, 1, 2, 3, 3}},
		{[]int{1, 1, 1, 1, 1, 1}, []int{1, 1}},
		{[]int{1, 1, 2, 3, 3, 3, 4, 5, 6}, []int{1, 1, 2, 3, 3, 4, 5, 6}},
		{[]int{1, 1, 2}, []int{1, 1, 2}},
	} {
		t.Run("best", func(t *testing.T) {
			t.Parallel()

			got := slices.Clone(tc.nums)
			res := removeDuplicates(got)
			if res != len(tc.want) || !slices.Equal(got[:res], tc.want) {
				t.Fatalf("removeDuplicates(%v) = %v, nums: %v, want %v and %v",
					tc.nums, res, got[:res], tc.want, len(tc.want))
			}
		})

		t.Run("recursion", func(t *testing.T) {
			t.Parallel()

			got := slices.Clone(tc.nums)
			res := removeDuplicatesRecursion(got)
			if res != len(tc.want) || !slices.Equal(got[:res], tc.want) {
				t.Fatalf("removeDuplicates(%v) = %v, nums: %v, want %v and %v",
					tc.nums, res, got[:res], tc.want, len(tc.want))
			}
		})
	}
}
