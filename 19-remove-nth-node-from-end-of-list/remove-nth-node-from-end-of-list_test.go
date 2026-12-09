package removenthnodefromendoflist

import (
	"slices"
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/linkedlist"
)

func TestRemoveNthFromEnd(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		in []int
		n  int
	}{
		{[]int{1, 2, 3, 4, 5}, 2},
		{[]int{1}, 1},
		{[]int{1, 2}, 1},
		{[]int{1, 2}, 2},
	} {
		i := len(tc.in) - tc.n
		want := slices.Delete(slices.Clone(tc.in), i, i+1)

		if got := removeNthFromEnd(linkedlist.FromSlice(tc.in), tc.n).Values(); !slices.Equal(got, want) {
			t.Fatalf("removeNthFromEnd(%v) = %v, want %v", tc.in, got, want)
		}
	}
}
