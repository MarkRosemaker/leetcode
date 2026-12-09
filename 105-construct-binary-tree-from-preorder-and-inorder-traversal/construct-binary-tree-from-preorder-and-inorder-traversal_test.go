package constructbinarytreefrompreorderandinordertraversal

import (
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

func TestBuildTree(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		preorder []int
		inorder  []int
		want     string
	}{
		{[]int{3, 9, 20, 15, 7}, []int{9, 3, 15, 20, 7}, "[3,9,20,null,null,15,7]"},
		{[]int{-1}, []int{-1}, "[-1]"},
	} {
		want := binarytree.MustParse[int](tc.want)

		if got := buildTree(tc.preorder, tc.inorder); !got.Equal(want) {
			t.Fatalf("buildTree(%v, %v) = %v, want %v", tc.preorder, tc.inorder, got, want)
		}
	}
}
