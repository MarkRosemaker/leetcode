package sametree

import (
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

func TestIsSameTree(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		p    string
		q    string
		want bool
	}{
		{"[1,2,3]", "[1,2,3]", true},
		{"[1,2]", "[1,null,2]", false},
		{"[1,2,1]", "[1,1,2]", false},
	} {
		p := binarytree.MustParse[int](tc.p)
		q := binarytree.MustParse[int](tc.q)
		if got := isSameTree(p, q); got != tc.want {
			t.Fatalf("isSameTree(%v, %v) = %v, want %v", p, q, got, tc.want)
		}
	}
}
