package houserobberiii

import (
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

func TestRob(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		root string
		want int
	}{
		// Maximum amount of money the thief can rob = 3 + 3 + 1 = 7.
		{"[3,2,3,null,3,null,1]", 7},
		// Maximum amount of money the thief can rob = 4 + 5 = 9.
		{"[3,4,5,1,3,null,1]", 9},
	} {
		root := binarytree.MustParse[int](tc.root)
		if got := rob(root); got != tc.want {
			t.Fatalf("rob(%v) = %v, want %v", root, got, tc.want)
		}
	}
}
