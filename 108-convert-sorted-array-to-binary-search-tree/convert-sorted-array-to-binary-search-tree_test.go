package convertsortedarraytobinarysearchtree

import (
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

func TestSortedArrayToBst(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums []int
		want string
	}{
		// [0,-10,5,null,-3,null,9] is also accepted:
		{[]int{-10, -3, 0, 5, 9}, "[0,-3,9,-10,null,5]"},
		// [1,3] and [3,1] are both a height-balanced BSTs.
		{[]int{1, 3}, "[3,1]"},
	} {
		want := binarytree.MustParse[int](tc.want)

		if got := sortedArrayToBST(tc.nums); !got.Equal(want) {
			t.Fatalf("sortedArrayToBST(%v) = %v, want %v", tc.nums, got, want)
		}
	}
}
