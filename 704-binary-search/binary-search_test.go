package binarysearch

import "testing"

func TestSearch(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums   []int
		target int
		want   int
	}{
		// 9 exists in nums and its index is 4
		{[]int{-1, 0, 3, 5, 9, 12}, 9, 4},
		// 2 does not exist in nums so return -1
		{[]int{-1, 0, 3, 5, 9, 12}, 2, -1},
		{[]int{-1, 0, 3, 5, 9, 12}, 3, 2},
		{[]int{2, 5}, 5, 1},
	} {
		if got := search(tc.nums, tc.target); got != tc.want {
			t.Fatalf("search(%v, %v) = %v, want %v", tc.nums, tc.target, got, tc.want)
		}
	}
}
