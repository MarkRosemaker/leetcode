package maximumdifferencebetweennodeandancestor

import (
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

func TestMaxAncestorDiff(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		root string
		want int
	}{
		// We have various ancestor-node differences, some of which are given below :
		// |8 - 3| = 5
		// |3 - 7| = 4
		// |8 - 1| = 7
		// |10 - 13| = 3
		// Among all possible differences, the maximum value of 7 is obtained by |8 - 1| = 7.
		{"[8,3,10,1,6,null,14,null,null,4,7,13]", 7},
		{"[1,null,2,null,0,3]", 3},
	} {
		root := binarytree.MustParse[int](tc.root)
		if got := maxAncestorDiff(root); got != tc.want {
			t.Fatalf("maxAncestorDiff(%v) = %v, want %v", root, got, tc.want)
		}
	}
}
