package reverselinkedlist

import (
	"slices"
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/linkedlist"
)

func TestReverseList(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		in   []int
		want []int
	}{
		{[]int{1, 2, 3, 4, 5}, []int{5, 4, 3, 2, 1}},
		{[]int{1, 2}, []int{2, 1}},
		{},
		{[]int{}, []int{}},
		{[]int{1}, []int{1}},
	} {
		got := reverseList(linkedlist.FromSlice(tc.in)).Values()
		if !slices.Equal(got, tc.want) {
			t.Fatalf("reverseList(%v) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
