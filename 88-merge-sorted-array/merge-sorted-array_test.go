package mergesortedarray

import (
	"slices"
	"testing"
)

func TestMerge(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums1 []int
		nums2 []int
		want  []int
	}{
		{
			[]int{1, 2, 3, 0, 0, 0},
			[]int{2, 5, 6},
			[]int{1, 2, 2, 3, 5, 6},
		},
		{
			[]int{1},
			[]int{},
			[]int{1},
		},
		{
			[]int{0},
			[]int{1},
			[]int{1},
		},
	} {
		n := len(tc.nums2)
		m := len(tc.nums1) - n

		got := slices.Clone(tc.nums1)
		merge(got, m, tc.nums2, n)

		if !slices.Equal(got, tc.want) {
			t.Fatalf("merge(%v,%v,%v,%v) = %v, want %v", tc.nums1, m, tc.nums2, n, got, tc.want)
		}
	}
}
