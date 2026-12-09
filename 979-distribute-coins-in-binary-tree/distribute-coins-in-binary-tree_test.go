package distributecoinsinbinarytree

import (
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

func TestDistributeCoins(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		root string
		want int
	}{
		// From the root of the tree, we move one coin to its left child, and one coin to its right child.
		{"[3,0,0]", 2},
		// From the left child of the root, we move two coins to the root [taking two moves]. Then, we move one coin from the root of the tree to the right child.
		{"[0,3,0]", 3},
		{"[1,0,2]", 2},
		{"[1,0,0,null,3]", 4},
	} {
		root := binarytree.MustParse[int](tc.root)
		if got := distributeCoins(root); got != tc.want {
			t.Fatalf("distributeCoins(%v) = %v, want %v", root, got, tc.want)
		}
	}
}
