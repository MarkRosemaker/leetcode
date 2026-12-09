package jumpgameii

import "testing"

func TestJump(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums []int
		want int
	}{
		// The minimum number of jumps to reach the last index is 2. Jump 1 step from index 0 to 1, then 3 steps to the last index.
		{[]int{2, 3, 1, 1, 4}, 2},
		{[]int{2, 3, 0, 1, 4}, 2},
		{[]int{7, 0, 9, 6, 9, 6, 1, 7, 9, 0, 1, 2, 9, 0, 3}, 2},

		{[]int{1}, 0},
		{[]int{0}, 0},
		{[]int{1, 3, 0, 0, 1, 1}, 3},
	} {
		if got := jump(tc.nums); got != tc.want {
			t.Fatalf("jump(%v) = %v, want %v", tc.nums, got, tc.want)
		}
	}
}
