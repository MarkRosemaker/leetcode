package checkcompletenessofabinarytree

import (
	"math"
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

func TestIsCompleteTree(t *testing.T) {
	t.Parallel()

	const null = math.MaxInt

	for _, tc := range []struct {
		root string
		want bool
	}{
		// Every level before the last is full (ie. levels with node-values {1} and {2, 3}), and all nodes in the last level ({4, 5, 6}) are as far left as possible.
		{"[1,2,3,4,5,6]", true},
		// The node with value 7 isn't as far left as possible.
		{"[1,2,3,4,5,null,7]", false},

		{"[1,2,3,5,null,7,8]", false},
		{"[1,2,3,4,5,6,7,8,9,10,11,12,13,null,null,15]", false},
		{"[1,2,3,4,5,6,7,8,9,10,11,12,13,null,null,15]", false},
	} {
		root := binarytree.MustParse[int](tc.root)
		if got := isCompleteTree(root); got != tc.want {
			t.Fatalf("isCompleteTree(%v) = %v, want %v", root, got, tc.want)
		}
	}
}
