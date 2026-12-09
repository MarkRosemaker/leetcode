package flattenbinarytreetolinkedlist

import (
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

func TestFlatten(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		root string
		want string
	}{
		{
			"[1,2,5,3,4,null,6]",
			"[1,null,2,null,3,null,4,null,5,null,6]",
		},
		{root: "[]", want: "[]"},
		{"[0]", "[0]"},
		{
			"[1,2,null,3,null,4,null,5,null,6]",
			"[1,null,2,null,3,null,4,null,5,null,6]",
		},
		{
			"[1,null,2,null,3,null,4,null,5,null,6]",
			"[1,null,2,null,3,null,4,null,5,null,6]",
		},
	} {
		root := binarytree.MustParse[int](tc.root)

		want := binarytree.MustParse[int](tc.want)
		rootStr := root.String()
		if flatten(root); !root.Equal(want) {
			t.Fatalf("flatten(%q) = %v, want %v", rootStr, root, want)
		}
	}
}
