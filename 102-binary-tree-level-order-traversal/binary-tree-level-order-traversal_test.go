package binarytreelevelordertraversal

import (
	"slices"
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

func TestLevelOrder(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		root string
		want [][]int
	}{
		{
			"[3,9,20,null,null,15,7]",
			[][]int{{3}, {9, 20}, {15, 7}},
		},
		{"[1]", [][]int{{1}}},
		{root: "[]"},
	} {
		root := binarytree.MustParse[int](tc.root)
		rootStr := root.String()
		if got := levelOrder(root); !slices.EqualFunc(got, tc.want, slices.Equal) {
			t.Fatalf("levelOrder(%q) = %v, want %v", rootStr, got, tc.want)
		}
	}
}
