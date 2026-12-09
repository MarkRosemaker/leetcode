package searchinsertposition

import "testing"

func TestSearchInsert(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums   []int
		target int
		want   int
	}{
		{[]int{1, 3, 5, 6}, 5, 2},
		{[]int{1, 3, 5, 6}, 2, 1},
		{[]int{1, 3, 5, 6}, 7, 4},
		{[]int{1, 3, 5, 6}, 0, 0},
		{[]int{1}, 0, 0},
		{[]int{1, 3}, 2, 1},
	} {
		if got := searchInsert(tc.nums, tc.target); got != tc.want {
			t.Fatalf("searchInsert(%v, %v) = %v, want %v", tc.nums, tc.target, got, tc.want)
		}
	}
}
