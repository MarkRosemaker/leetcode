package maximumproductsubarray

import (
	"testing"
)

func TestMaxProduct(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums []int
		want int
	}{
		// Explanation: [2,3] has the largest product 6.
		{[]int{2, 3, -2, 4}, 6},
		// Explanation: The result cannot be 2, because [-2,-1] is not a subarray.
		{[]int{-2, 0, -1}, 0},
		{[]int{0, -1, -2}, 2},
		{[]int{0, -1, 0}, 0},
		{[]int{0, 1, 0}, 1},
		{[]int{0, 1, -1}, 1},
		{[]int{-1, 1, 0}, 1},
	} {
		if got := maxProduct(tc.nums); got != tc.want {
			t.Fatalf("maxProduct(%v) = %v, want %v", tc.nums, got, tc.want)
		}
	}
}
