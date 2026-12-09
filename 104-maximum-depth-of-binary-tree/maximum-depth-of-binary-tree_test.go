package maximumdepthofbinarytree

import (
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

func TestMaxDepth(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		root string
		want int
	}{
		{"[3,9,20,null,null,15,7]", 3},
		{"[1,null,2]", 2},
		{"[]", 0},
		{"[0]", 1},
	} {
		root := binarytree.MustParse[int](tc.root)
		if got := maxDepth(root); got != tc.want {
			t.Fatalf("maxDepth(%v) = %v, want %v", root, got, tc.want)
		}
	}
}
