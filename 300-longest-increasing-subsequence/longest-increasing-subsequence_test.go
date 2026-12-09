package longestincreasingsubsequence

import "testing"

func TestLengthOfLis(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums []int
		want int
	}{
		// The longest increasing subsequence is [2,3,7,101], therefore the length is 4.
		{[]int{10, 9, 2, 5, 3, 7, 101, 18}, 4},
		{[]int{0, 1, 0, 3, 2, 3}, 4},
		{[]int{7, 7, 7, 7, 7, 7, 7}, 1},
		{[]int{1, 3, 6, 7, 9, 4, 10, 5, 6}, 6},
		{[]int{0}, 1},
	} {
		if got := lengthOfLIS(tc.nums); got != tc.want {
			t.Fatalf("lengthOfLIS(%v) = %v, want %v", tc.nums, got, tc.want)
		}
	}
}
