package longestsubsequencewithdecreasingadjacentdifference

import (
	"slices"
	"testing"
)

func TestLongestSubsequence(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums []int
		want int
	}{
		// The longest subsequence is [16, 6, 3] with the absolute adjacent differences [10, 3].
		{[]int{16, 6, 3}, 3},
		// The longest subsequence is [6, 4, 2, 1] with the absolute adjacent differences [2, 2, 1].
		{[]int{6, 5, 3, 4, 2, 1}, 4},
		// The longest subsequence is [10, 20, 10, 19, 10] with the absolute adjacent differences [10, 10, 9, 9].
		{[]int{10, 20, 10, 19, 10, 20}, 5},
		{slices.Repeat([]int{3, 2, 1}, 20), 41},
		{[]int{1, 300}, 2},
		{[]int{300, 1}, 2},
		// subsequence is [3, 4, 3, 2] with the absolute adjacent differences [1, 1, 1]
		{[]int{3, 4, 3, 1, 2}, 4},
		// subsequence is [5 8 9 8 7 7] with the absolute adjacent differences [3, 1, 1, 1, 0]
		{[]int{5, 8, 9, 8, 6, 1, 7, 4, 7}, 6},
	} {
		if got := longestSubsequence(tc.nums); got != tc.want {
			t.Fatalf("longestSubsequence(%v) = %v, want %v", tc.nums, got, tc.want)
		}
	}
}
