package subtreeofanothertree

import (
	"math"
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

func TestIsSubtree(t *testing.T) {
	t.Parallel()

	const null = math.MaxInt

	for _, tc := range []struct {
		root    string
		subRoot string
		want    bool
	}{
		{"[3,4,5,1,2]", "[4,1,2]", true},
		{"[3,4,5,1,2,null,null,null,null,0]", "[4,1,2]", false},
		{
			"[1,null,1,null,1,null,1,null,1,null,1,null,1,null,1,null,1,null,1,null,1,2]",
			"[1,null,1,null,1,null,1,null,1,null,1,2]",
			true,
		},
	} {
		root := binarytree.MustParse[int](tc.root)
		subRoot := binarytree.MustParse[int](tc.subRoot)
		if got := isSubtree(root, subRoot); got != tc.want {
			t.Fatalf("isSubtree(%v, %v) = %v, want %v", root, subRoot, got, tc.want)
		}
	}
}
