package topkfrequentelements

import (
	"slices"
	"testing"
)

func TestTopKFrequent(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums []int
		k    int
		want []int
	}{
		{[]int{1, 1, 1, 2, 2, 3}, 2, []int{1, 2}},
		{[]int{1}, 1, []int{1}},
	} {
		if got := topKFrequent(tc.nums, tc.k); !slices.Equal(got, tc.want) {
			t.Fatalf("topKFrequent(%v, %v) = %v, want %v", tc.nums, tc.k, got, tc.want)
		}

		if got := topKFrequent2(tc.nums, tc.k); !slices.Equal(got, tc.want) {
			t.Fatalf("topKFrequent(%v, %v) = %v, want %v", tc.nums, tc.k, got, tc.want)
		}
	}
}
