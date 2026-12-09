package mergeinbetweenlinkedlists

import (
	"slices"
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/linkedlist"
)

func TestMergeInBetween(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		list1 []int
		a     int
		b     int
		list2 []int
		want  []int
	}{
		// We remove the nodes 3 and 4 and put the entire list2 in their place. The blue edges and nodes in the above figure indicate the result.
		{[]int{0, 1, 2, 3, 4, 5}, 3, 4, []int{1000000, 1000001, 1000002}, []int{0, 1, 2, 1000000, 1000001, 1000002, 5}},
		// The blue edges and nodes in the above figure indicate the result.
		{[]int{0, 1, 2, 3, 4, 5, 6}, 2, 5, []int{1000000, 1000001, 1000002, 1000003, 1000004}, []int{0, 1, 1000000, 1000001, 1000002, 1000003, 1000004, 6}},
	} {
		list1 := linkedlist.FromSlice(tc.list1)
		list2 := linkedlist.FromSlice(tc.list2)
		if got := mergeInBetween(list1, tc.a, tc.b, list2); !slices.Equal(got.Values(), tc.want) {
			t.Fatalf("mergeInBetween(%v, %v, %v, %v) = %v, want %v", tc.list1, tc.a, tc.b, tc.list2, got, tc.want)
		}
	}
}
