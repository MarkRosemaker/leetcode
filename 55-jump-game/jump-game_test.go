package jumpgame

import "testing"

func TestCanJump(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums []int
		want bool
	}{
		// Jump 1 step from index 0 to 1, then 3 steps to the last index.
		{[]int{2, 3, 1, 1, 4}, true},
		// You will always arrive at index 3 no matter what. Its maximum jump length is 0, which makes it impossible to reach the last index.
		{[]int{3, 2, 1, 0, 4}, false},
		{[]int{0}, true},
		{[]int{2, 5, 0, 0}, true},
		{[]int{1}, true},
	} {
		if got := canJump(tc.nums); got != tc.want {
			t.Fatalf("canJump(%v) = %v, want %v", tc.nums, got, tc.want)
		}
	}
}
