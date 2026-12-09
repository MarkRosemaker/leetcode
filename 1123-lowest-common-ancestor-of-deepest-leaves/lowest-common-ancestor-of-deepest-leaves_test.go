package lowestcommonancestorofdeepestleaves

import (
	"math"
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

func TestLcaDeepestLeaves(t *testing.T) {
	t.Parallel()

	const null = math.MaxInt

	for _, tc := range []struct {
		root string
		want string
	}{
		// We return the node with value 2, colored in yellow in the diagram.
		// The nodes coloured in blue are the deepest leaf-nodes of the tree.
		// Note that nodes 6, 0, and 8 are also leaf nodes, but the depth of them is 2, but the depth of nodes 7 and 4 is 3.
		{"[3,5,1,6,2,0,8,null,null,7,4]", "[2,7,4]"},
		// The root is the deepest node in the tree, and it's the lca of itself.
		{"[1]", "[1]"},
		// The deepest leaf node in the tree is 2, the lca of one node is itself.
		{"[0,1,3,null,2]", "[2]"},
		{"[1,2,3,4]", "[4]"},
		{"[1,2,null,3,4,null,6,null,5]", "[2,3,4,null,6,null,5]"},
	} {
		root := binarytree.MustParse[int](tc.root)
		want := binarytree.MustParse[int](tc.want)
		if got := lcaDeepestLeaves(root); !got.Equal(want) {
			t.Fatalf("lcaDeepestLeaves(%v) = %v, want %v", root, got, want)
		}
	}
}
