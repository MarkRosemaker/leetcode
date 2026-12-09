package binarytreemaximumpathsum

import (
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

func TestMaxPathSum(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		root string
		want int
	}{
		{"[1,2,3]", 6},
		// Explanation: The optimal path is 15 -> 20 -> 7 with a path sum of 15 + 20 + 7 = 42.
		{"[-10,9,20,null,null,15,7]", 42},
		{"[-3]", -3},
		{"[2,-1]", 2},
		{"[9,6,-3,null,null,-6,2,null,null,2,null,-6,-6,-6]", 16},
		{"[2,null,-1]", 2},
	} {
		root := binarytree.MustParse[int](tc.root)
		rootStr := root.String()
		if got := maxPathSum(root); got != tc.want {
			t.Fatalf("maxPathSum(%q) = %d, want %d", rootStr, got, tc.want)
		}
	}
}
