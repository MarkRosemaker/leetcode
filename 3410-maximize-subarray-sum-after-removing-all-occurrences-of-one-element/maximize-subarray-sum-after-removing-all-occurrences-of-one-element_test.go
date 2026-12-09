package maximizesubarraysumafterremovingalloccurrencesofoneelement

import (
	"testing"
)

func TestMaxSubarraySum(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums []int
		want int64
	}{
		// Explanation:
		// We can have the following arrays after at most one operation:
		// The original array is nums = [-3, 2, -2, -1, 3, -2, 3]. The maximum subarray sum is 3 + (-2) + 3 = 4.
		// Deleting all occurences of x = -3 results in nums = [2, -2, -1, 3, -2, 3]. The maximum subarray sum is 3 + (-2) + 3 = 4.
		// Deleting all occurences of x = -2 results in nums = [-3, 2, -1, 3, 3]. The maximum subarray sum is 2 + (-1) + 3 + 3 = 7.
		// Deleting all occurences of x = -1 results in nums = [-3, 2, -2, 3, -2, 3]. The maximum subarray sum is 3 + (-2) + 3 = 4.
		// Deleting all occurences of x = 3 results in nums = [-3, 2, -2, -1, -2]. The maximum subarray sum is 2.
		// The output is max(4, 4, 7, 4, 2) = 7.
		{[]int{-3, 2, -2, -1, 3, -2, 3}, 7},
		// Explanation:
		// It is optimal to not perform any operations.
		{[]int{1, 2, 3, 4}, 10},
		{[]int{-24, -29, 45, 48, -32, 25, 11, -7, 27, -21, -38, -35, 47, 39, -48, -48}, 149},
		{[]int{-2, -2, -2}, -2},
		{[]int{-2, -2, -1}, -1},
	} {
		if got := maxSubarraySum(tc.nums); got != tc.want {
			t.Fatalf("maxSubarraySum(%v) = %v, want %v", tc.nums, got, tc.want)
		}
	}
}
