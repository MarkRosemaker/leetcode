package validatebinarysearchtree

import (
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

func TestIsValidBst(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		root string
		want bool
	}{
		{"[2,1,3]", true},
		// The root node's value is 5 but its right child's value is 4.
		{"[5,1,4,null,null,3,6]", false},
		{"[1,1]", false},
		{"[5,4,6,null,null,3,7]", false},
		{"[3,1,5,0,2,4,6]", true},
	} {
		root := binarytree.MustParse[int](tc.root)
		if got := isValidBST(root); got != tc.want {
			t.Fatalf("isValidBST(%v) = %v, want %v", root, got, tc.want)
		}
	}
}
