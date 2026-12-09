package rotatearray

import (
	"slices"
	"testing"
)

func TestRotate(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums []int
		k    int
		want []int
	}{
		// rotate 1 steps to the right: [7,1,2,3,4,5,6]
		// rotate 2 steps to the right: [6,7,1,2,3,4,5]
		// rotate 3 steps to the right: [5,6,7,1,2,3,4]
		{[]int{1, 2, 3, 4, 5, 6, 7}, 3, []int{5, 6, 7, 1, 2, 3, 4}},
		// rotate 1 steps to the right: [99,-1,-100,3]
		// rotate 2 steps to the right: [3,99,-1,-100]
		{[]int{-1, -100, 3, 99}, 2, []int{3, 99, -1, -100}},

		{[]int{1, 2, 3, 4, 5, 6, 7}, 7, []int{1, 2, 3, 4, 5, 6, 7}},
	} {
		got := slices.Clone(tc.nums)

		if rotate(got, tc.k); !slices.Equal(got, tc.want) {
			t.Fatalf("rotate(%v, %v) -> %v, want %v", tc.nums, tc.k, got, tc.want)
		}
	}
}
