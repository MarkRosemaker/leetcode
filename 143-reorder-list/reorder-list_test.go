package reorderlist

import (
	"slices"
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/linkedlist"
)

func TestReorderList(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		in   []int
		want []int
	}{
		{[]int{1, 2, 3, 4}, []int{1, 4, 2, 3}},
		{[]int{1, 2, 3, 4, 5}, []int{1, 5, 2, 4, 3}},
	} {
		got := linkedlist.FromSlice(tc.in)
		if reorderList(got); !slices.Equal(got.Values(), tc.want) {
			t.Fatalf("reorderList(%v) = %v, want %v", tc.in, got.Values(), tc.want)
		}
	}
}
