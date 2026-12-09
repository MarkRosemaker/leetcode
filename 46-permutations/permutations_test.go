package permutations

import (
	"slices"
	"testing"
)

func TestPermute(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums []int
		want [][]int
	}{
		{[]int{1, 2, 3}, [][]int{{1, 2, 3}, {1, 3, 2}, {2, 1, 3}, {2, 3, 1}, {3, 1, 2}, {3, 2, 1}}},
		{[]int{0, 1}, [][]int{{0, 1}, {1, 0}}},
		{[]int{1}, [][]int{{1}}},
		{nil, nil},
	} {
		got := permute(tc.nums)
		slices.SortFunc(got, cmpSlice)
		slices.SortFunc(tc.want, cmpSlice)

		if !slices.EqualFunc(got, tc.want, slices.Equal) {
			t.Fatalf("permute(%v) = %v, want %v", tc.nums, got, tc.want)
		}
	}
}

func cmpSlice(a, b []int) int {
	if len(a) != len(b) {
		return len(a) - len(b)
	}

	for i, x := range a {
		if y := b[i]; x != y {
			return x - y
		}
	}

	return 0
}
