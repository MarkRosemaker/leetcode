package binarytreepaths

import (
	"slices"
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

func TestBinaryTreePaths(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		root string
		want []string
	}{
		{"[1,2,3,null,5]", []string{"1->2->5", "1->3"}},
		{"[1]", []string{"1"}},

		{"[1,2]", []string{"1->2"}},
		{"[1,2,3,5,6]", []string{"1->2->5", "1->2->6", "1->3"}},
	} {
		root := binarytree.MustParse[int](tc.root)
		if got := binaryTreePaths(root); !slices.Equal(got, tc.want) {
			t.Fatalf("binaryTreePaths(%v) = %q, want %q", root, got, tc.want)
		}
	}
}
