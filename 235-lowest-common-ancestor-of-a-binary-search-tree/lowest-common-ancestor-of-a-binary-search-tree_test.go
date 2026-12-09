package lowestcommonancestorofabinarysearchtree

import (
	"math"
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

func TestLowestCommonAncestor(t *testing.T) {
	t.Parallel()

	const null = math.MaxInt

	for _, tc := range []struct {
		root string
		p    int
		q    int
		want int
	}{
		// The LCA of nodes 2 and 8 is 6.
		{"[6,2,8,0,4,7,9,null,null,3,5]", 2, 8, 6},
		// The LCA of nodes 2 and 4 is 2, since a node can be a descendant of itself according to the LCA definition.
		{"[6,2,8,0,4,7,9,null,null,3,5]", 2, 4, 2},
		{"[2,1]", 2, 1, 2},
		{"[2,1]", 2, 1, 2},

		{"[6,2,8,0,4,7,9,null,null,3,5]", 3, 5, 4},
		{"[6,2,8,0,4,7,9,null,null,3,5]", 3, 5, 4},
	} {
		root := binarytree.MustParse[int](tc.root)
		p := getNode(root, tc.p)
		q := getNode(root, tc.q)
		want := getNode(root, tc.want)

		if got := lowestCommonAncestor(root, p, q); got != want {
			t.Fatalf("lowestCommonAncestor(%v, %v, %v) = %v, want %v", root, tc.p, tc.q, got, tc.want)
		}
	}
}

func getNode(n *TreeNode, val int) *TreeNode {
	if n == nil || n.Val == val {
		return n
	}

	if res := getNode(n.Left, val); res != nil {
		return res
	}

	return getNode(n.Right, val)
}
