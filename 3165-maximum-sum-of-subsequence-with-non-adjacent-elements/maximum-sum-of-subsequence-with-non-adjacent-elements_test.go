package maximumsumofsubsequencewithnonadjacentelements

import (
	"testing"
)

func TestMaximumSumSubsequence(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums    []int
		queries [][]int
		want    int
	}{
		// Explanation:
		// After the 1st query, nums = [3,-2,9] and the maximum sum of a subsequence with non-adjacent elements is 3 + 9 = 12.
		// After the 2nd query, nums = [-3,-2,9] and the maximum sum of a subsequence with non-adjacent elements is 9.
		{[]int{3, 5, 9}, [][]int{{1, -2}, {0, -3}}, 21},
		// Explanation:
		// After the 1st query, nums = [-5,-1] and the maximum sum of a subsequence with non-adjacent elements is 0 (choosing an empty subsequence).
		{[]int{0, -1}, [][]int{{0, -5}}, 0},
		{[]int{0, 3, 3, 3, 1, -2}, [][]int{{4, 0}, {1, 0}}, 9},
	} {
		if got := maximumSumSubsequence(tc.nums, tc.queries); got != tc.want {
			t.Fatalf("maximumSumSubsequence(%v, %v) = %v, want %v", tc.nums, tc.queries, got, tc.want)
		}
	}
}
