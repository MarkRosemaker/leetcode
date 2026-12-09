package searchinrotatedsortedarray

import (
	"testing"
)

const maxLen = 5

func TestSearch(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums   []int
		target int
		want   int
	}{
		{[]int{4, 5, 6, 7, 0, 1, 2}, 0, 4},
		{[]int{4, 5, 6, 7, 0, 1, 2}, 3, -1},
		{[]int{1}, 0, -1},

		{[]int{1, 2, 3, 5, 6, 7}, 4, -1},
	} {
		if got := search(tc.nums, tc.target); got != tc.want {
			t.Fatalf("search(%v, %v) = %v, want %v", tc.nums, tc.target, got, tc.want)
		}
	}

	// test [0, ..., n-1] rotated 0 to n times
	for n := 1; n < maxLen; n++ {
		for numRotations := range n + 1 {
			nums := rotate(n, numRotations)

			for target := range n {
				want := (n - numRotations + target) % n
				if got := search(nums, target); got != want {
					t.Fatalf("search(%v, %v) = %v, want %v", nums, target, got, want)
				}
			}

			target := n + 1
			want := -1
			if got := search(nums, target); got != want {
				t.Fatalf("search(%v, %v) = %v, want %v", nums, target, got, want)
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
