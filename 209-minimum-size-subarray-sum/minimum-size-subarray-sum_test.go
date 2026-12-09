package minimumsizesubarraysum

import "testing"

func TestMinSubArrayLen(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		target int
		nums   []int
		want   int
	}{
		// The subarray [4,3] has the minimal length under the problem constraint.
		{7, []int{2, 3, 1, 2, 4, 3}, 2},
		{4, []int{1, 4, 4}, 1},
		{11, []int{1, 1, 1, 1, 1, 1, 1, 1}, 0},
	} {
		if got := minSubArrayLen(tc.target, tc.nums); got != tc.want {
			t.Fatalf("minSubArrayLen(%v, %v) = %v, want %v", tc.target, tc.nums, got, tc.want)
		}
	}
}
