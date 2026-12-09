package reverselinkedlistii

import (
	"slices"
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/linkedlist"
)

func TestReverseBetween(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		head  []int
		left  int
		right int
		want  []int
	}{
		{[]int{1, 2, 3, 4, 5}, 2, 4, []int{1, 4, 3, 2, 5}},
		{[]int{5}, 1, 1, []int{5}},

		{[]int{3, 5}, 1, 2, []int{5, 3}},
		{[]int{1, 2, 3, 4}, 1, 4, []int{4, 3, 2, 1}},
	} {
		head := linkedlist.FromSlice(tc.head)
		if got := reverseBetween(head, tc.left, tc.right); !slices.Equal(got.Values(), tc.want) {
			t.Fatalf("reverseBetween(%v, %v, %v) = %v, want %v", tc.head, tc.left, tc.right, got, tc.want)
		}
	}
}
