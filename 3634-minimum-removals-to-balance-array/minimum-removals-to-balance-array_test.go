package minimumremovalstobalancearray

import (
	"testing"
)

func TestMinRemoval(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums []int
		k    int
		want int
	}{
		// Remove nums[2] = 5 to get nums = [2, 1].
		// Now max = 2, min = 1 and max <= min * k as 2 <= 1 * 2. Thus, the answer is 1.
		{[]int{2, 1, 5}, 2, 1},
		// Remove nums[0] = 1 and nums[3] = 9 to get nums = [6, 2].
		// Now max = 6, min = 2 and max <= min * k as 6 <= 2 * 3. Thus, the answer is 2.
		{[]int{1, 6, 2, 9}, 3, 2},
		// Since nums is already balanced as 6 <= 4 * 2, no elements need to be removed.
		{[]int{4, 6}, 2, 0},

		{[]int{1, 10, 10, 10}, 2, 1},
		{[]int{1, 1, 1, 10}, 2, 1},
		{[]int{1, 1, 1, 10, 10, 10, 10, 10, 10}, 2, 3},
		{[]int{9514, 4037, 4183, 20670, 24972, 13008, 31534, 34223, 22722, 7793, 15527, 37410, 28870, 7506, 3485, 19748, 26934, 333, 38955, 831, 6658, 24063, 10075, 14595, 15246, 5715, 3382, 27295, 6093, 24611, 14191, 31204, 14631, 12630}, 1, 33},
	} {
		if got := minRemoval(tc.nums, tc.k); got != tc.want {
			t.Fatalf("minRemoval(%v, %v) = %v, want %v", tc.nums, tc.k, got, tc.want)
		}
	}
}
