package findminimuminrotatedsortedarray

import (
	"testing"
)

const maxLen = 5

func TestFindMin(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums []int
		want int
	}{
		// Explanation: The original array was [1,2,3,4,5] rotated 3 times.
		{[]int{3, 4, 5, 1, 2}, 1},
		// Explanation: The original array was [0,1,2,4,5,6,7] and it was rotated 4 times.
		{[]int{4, 5, 6, 7, 0, 1, 2}, 0},
		// Explanation: The original array was [11,13,15,17] and it was rotated 4 times.
		{[]int{11, 13, 15, 17}, 11},
	} {
		if got := findMin(tc.nums); got != tc.want {
			t.Fatalf("findMin(%v) = %v, want %v", tc.nums, got, tc.want)
		}
	}

	// test [0, ..., n-1] rotated 0 to n times, should always return 0
	const want = 0
	for n := 1; n < maxLen; n++ {
		for numRotations := range n + 1 {
			nums := rotate(n, numRotations)
			if got := findMin(nums); got != want {
				t.Fatalf("findMin(%v) = %v, want %v", nums, got, want)
			}
		}
	}
}

func rotate(n, numRotations int) []int {
	res := make([]int, n)
	for i := range n {
		res[i] = (i + numRotations) % n
	}

	return res
}
