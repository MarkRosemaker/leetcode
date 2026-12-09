package binarytreezigzaglevelordertraversal

import (
	"math"
	"slices"
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

func TestZigzagLevelOrder(t *testing.T) {
	t.Parallel()

	const null = math.MaxInt

	for _, tc := range []struct {
		root string
		want [][]int
	}{
		{"[3,9,20,null,null,15,7]", [][]int{{3}, {20, 9}, {15, 7}}},
		{"[1]", [][]int{{1}}},
		{"[]", [][]int{}},

		{"[1,2,3,4,null,null,5]", [][]int{{1}, {3, 2}, {4, 5}}},
	} {
		root := binarytree.MustParse[int](tc.root)
		if got := zigzagLevelOrder(root); !slices.EqualFunc(got, tc.want, slices.Equal) {
			t.Fatalf("zigzagLevelOrder(%v) = %v, want %v", root, got, tc.want)
		}
	}
}
