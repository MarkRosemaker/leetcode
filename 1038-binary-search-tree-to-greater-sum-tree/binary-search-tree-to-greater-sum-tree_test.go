package binarysearchtreetogreatersumtree

import (
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

func TestBstToGst(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		root string
		want string
	}{
		{"[4,1,6,0,2,5,7,null,null,null,3,null,null,null,8]", "[30,36,21,36,35,26,15,null,null,null,33,null,null,null,8]"},
		{"[0,null,1]", "[1,null,1]"},
		{"[1,0,2]", "[3,3,2]"},
		{"[3,2,4,1]", "[7,9,4,10]"},
	} {
		root := binarytree.MustParse[int](tc.root)
		want := binarytree.MustParse[int](tc.want)
		if got := bstToGst(root); !got.Equal(want) {
			t.Fatalf("bstToGst(%v) = %v, want %v", root, got, want)
		}
	}
}
