package kthsmallestelementinabst

import (
	"math"
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

func TestKthSmallest(t *testing.T) {
	t.Parallel()

	const null = math.MaxInt

	for _, tc := range []struct {
		root string
		k    int
		want int
	}{
		{"[3,1,4,null,2]", 1, 1},
		{"[5,3,6,2,4,null,null,1]", 3, 3},
	} {
		root := binarytree.MustParse[int](tc.root)

		if got := kthSmallest(root, tc.k); got != tc.want {
			t.Fatalf("kthSmallest(%v, %v) = %v, want %v", root, tc.k, got, tc.want)
		}
	}
}
