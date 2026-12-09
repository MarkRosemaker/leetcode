package swapnodesinpairs

import (
	"slices"
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/linkedlist"
)

func TestSwapPairs(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		head []int
		want []int
	}{
		{[]int{1, 2, 3, 4}, []int{2, 1, 4, 3}},
		{[]int{}, []int{}},
		{[]int{1}, []int{1}},
	} {
		head := linkedlist.FromSlice(tc.head)
		if got := swapPairs(head); !slices.Equal(got.Values(), tc.want) {
			t.Fatalf("swapPairs(%v) = %v, want %v", head, got, tc.want)
		}

		head = linkedlist.FromSlice(tc.head)
		if got := swapPairsRecursive(head); !slices.Equal(got.Values(), tc.want) {
			t.Fatalf("swapPairsRecursive(%v) = %v, want %v", head, got, tc.want)
		}
	}
}
