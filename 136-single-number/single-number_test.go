package singlenumber

import "testing"

func TestSingleNumber(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums []int
		want int
	}{
		{[]int{2, 2, 1}, 1},
		{[]int{4, 1, 2, 1, 2}, 4},
		{[]int{1}, 1},
		{[]int{1, 2, 1, 2, 4}, 4},
		{[]int{1, 3, 1, -1, 3}, -1},
	} {
		if got := singleNumber(tc.nums); got != tc.want {
			t.Fatalf("singleNumber(%v) = %v, want %v", tc.nums, got, tc.want)
		}
	}
}
