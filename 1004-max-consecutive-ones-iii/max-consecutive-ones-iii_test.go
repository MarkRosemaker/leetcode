package maxconsecutiveonesiii

import "testing"

func TestLongestOnes(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums []int
		k    int
		want int
	}{
		// [1,1,1,0,0,1,1,1,1,1,1]
		// Bolded numbers were flipped from 0 to 1. The longest subarray is underlined.
		{[]int{1, 1, 1, 0, 0, 0, 1, 1, 1, 1, 0}, 2, 6},
		// [0,0,1,1,1,1,1,1,1,1,1,1,0,0,0,1,1,1,1]
		// Bolded numbers were flipped from 0 to 1. The longest subarray is underlined.
		{[]int{0, 0, 1, 1, 0, 0, 1, 1, 1, 0, 1, 1, 0, 0, 0, 1, 1, 1, 1}, 3, 10},

		{[]int{1, 1}, 3, 2},
	} {
		if got := longestOnes(tc.nums, tc.k); got != tc.want {
			t.Fatalf("longestOnes(%v, %v) = %v, want %v", tc.nums, tc.k, got, tc.want)
		}
	}
}
