package hindex

import (
	"slices"
	"testing"
)

func TestHIndex(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		citations []int
		want      int
	}{
		// [3,0,6,1,5] means the researcher has 5 papers in total and each of them had received 3, 0, 6, 1, 5 citations respectively.
		// Since the researcher has 3 papers with at least 3 citations each and the remaining two with no more than 3 citations each, their h-index is 3.
		{[]int{3, 0, 6, 1, 5}, 3},
		{[]int{1, 3, 1}, 1},
		{[]int{0}, 0},
	} {
		if got := hIndex(slices.Clone(tc.citations)); got != tc.want {
			t.Fatalf("hIndex(%v) = %v, want %v", tc.citations, got, tc.want)
		}
	}
}
