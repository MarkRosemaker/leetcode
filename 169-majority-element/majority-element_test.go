package majorityelement

import (
	"testing"
)

func TestMajorityElement(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums []int
		want int
	}{
		{[]int{3, 2, 3}, 3},
		{[]int{2, 2, 1, 1, 1, 2, 2}, 2},

		{[]int{1, 2, 3, 4, 5, 6, 7, 2, 2, 2, 2, 2, 2}, 2},
	} {
		if got := majorityElement(tc.nums); got != tc.want {
			t.Fatalf("foo(%v) = %v, want %v", tc.nums, got, tc.want)
		}
	}
}
