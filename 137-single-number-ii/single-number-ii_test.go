package singlenumberii

import "testing"

func TestSingleNumber(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums []int
		want int
	}{
		{[]int{2, 2, 3, 2}, 3},
		{[]int{0, 1, 0, 1, 0, 1, 99}, 99},
		{[]int{0, 1, 0, 1, 0, 1, 99}, 99},

		{[]int{-2, -2, 1, 1, 4, 1, 4, 4, -4, -2}, -4},
	} {
		if got := singleNumber(tc.nums); got != tc.want {
			t.Fatalf("singleNumber(%v) = %v, want %v", tc.nums, got, tc.want)
		}
	}
}
