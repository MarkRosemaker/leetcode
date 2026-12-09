package invertbinarytree

import (
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

func TestInvertTree(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		root string
		want string
	}{
		{"[4,2,7,1,3,6,9]", "[4,7,2,9,6,3,1]"},
		{"[2,1,3]", "[2,3,1]"},
		{root: "[]", want: "[]"},
	} {
		root := binarytree.MustParse[int](tc.root)
		want := binarytree.MustParse[int](tc.want)

		rootStr := root.String()
		if got := invertTree(root); !got.Equal(want) {
			t.Fatalf("invertTree(%q) = %q, want %v", rootStr, got, want)
		}
	}
}
