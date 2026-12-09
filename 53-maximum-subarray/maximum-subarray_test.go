package maximumsubarray

import "testing"

func TestMaxSubArray(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums []int
		want int
	}{
		// The subarray [4,-1,2,1] has the largest sum 6.
		{[]int{-2, 1, -3, 4, -1, 2, 1, -5, 4}, 6},
		// The subarray [1] has the largest sum 1.
		{[]int{1}, 1},
		// The subarray [5,4,-1,7,8] has the largest sum 23.
		{[]int{5, 4, -1, 7, 8}, 23},
		{[]int{-1}, -1},
		{[]int{-1, -2}, -1},
		{[]int{1, 2, -1, -2, 2, 1, -2, 1, 4, -5, 4}, 6},
		{[]int{-2, -1}, -1},
	} {
		if got := maxSubArray(tc.nums); got != tc.want {
			t.Fatalf("maxSubArray(%v) = %v, want %v", tc.nums, got, tc.want)
		}

		if got := maxSubArray2(tc.nums); got != tc.want {
			t.Fatalf("maxSubArray(%v) = %v, want %v", tc.nums, got, tc.want)
		}
	}
}
