package subarrayswithkdifferentintegers

import "testing"

func TestSubarraysWithKDistinct(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums []int
		k    int
		want int
	}{
		// Subarrays formed with exactly 2 different integers: [1,2], [2,1], [1,2], [2,3], [1,2,1], [2,1,2], [1,2,1,2]
		{[]int{1, 2, 1, 2, 3}, 2, 7},
		// Subarrays formed with exactly 3 different integers: [1,2,1,3], [2,1,3], [1,3,4].
		{[]int{1, 2, 1, 3, 4}, 3, 3},

		{[]int{2, 1, 2, 1, 1}, 3, 0},
		{[]int{2, 2, 1, 2, 2, 2, 1, 1}, 2, 23},
		{[]int{1, 2}, 1, 2},
	} {
		if got := subarraysWithKDistinct(tc.nums, tc.k); got != tc.want {
			t.Fatalf("subarraysWithKDistinct(%v, %v) = %v, want %v", tc.nums, tc.k, got, tc.want)
		}
	}
}
