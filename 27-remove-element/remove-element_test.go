package removeelement

import (
	"slices"
	"sort"
	"testing"
)

func TestRemoveElement(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums []int
		val  int
		want []int
	}{
		{[]int{3, 2, 2, 3}, 3, []int{2, 2}},
		{[]int{0, 1, 2, 2, 3, 0, 4, 2}, 2, []int{0, 1, 4, 0, 3}},
	} {
		sort.Ints(tc.want)

		got := slices.Clone(tc.nums)
		k := removeElement(got, tc.val)
		sort.Ints(got[:k]) // Sort the first k elements of nums

		if k != len(tc.want) || !slices.Equal(got[:k], tc.want) {
			t.Fatalf("removeElement(%v, %v) = %v, got: %v, want %v",
				tc.nums, tc.val, k, got[:k], tc.want)
		}
	}
}
