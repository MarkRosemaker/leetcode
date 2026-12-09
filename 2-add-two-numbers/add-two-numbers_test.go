package addtwonumbers

import (
	"slices"
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/linkedlist"
)

func TestAddTwoNumbers(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		l1   []int
		l2   []int
		want []int
	}{
		// 342 + 465 = 807.
		{[]int{2, 4, 3}, []int{5, 6, 4}, []int{7, 0, 8}},
		{[]int{0}, []int{0}, []int{0}},
		{[]int{9, 9, 9, 9, 9, 9, 9}, []int{9, 9, 9, 9}, []int{8, 9, 9, 9, 0, 0, 0, 1}},
	} {
		l1 := linkedlist.FromSlice(tc.l1)
		l2 := linkedlist.FromSlice(tc.l2)
		if got := addTwoNumbers(l1, l2); !slices.Equal(got.Values(), tc.want) {
			t.Fatalf("addTwoNumbers(%v, %v) = %v, want %v", l1, l2, got, tc.want)
		}
	}
}
