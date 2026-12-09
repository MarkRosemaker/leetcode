package insertionsortlist

import (
	"slices"
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/linkedlist"
)

func TestInsertionSortList(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		head []int
		want []int
	}{
		{[]int{4, 2, 1, 3}, []int{1, 2, 3, 4}},
		{[]int{-1, 5, 3, 4, 0}, []int{-1, 0, 3, 4, 5}},
	} {
		head := linkedlist.FromSlice(tc.head)
		if got := insertionSortList(head); !slices.Equal(got.Values(), tc.want) {
			t.Fatalf("insertionSortList(%v) = %v, want %v", head, got, tc.want)
		}
	}
}
