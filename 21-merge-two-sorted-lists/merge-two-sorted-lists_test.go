package mergetwosortedlists

import (
	"slices"
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/linkedlist"
)

func TestMergeTwoLists(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		list1 []int
		list2 []int
		want  []int
	}{
		{[]int{1, 2, 4}, []int{1, 3, 4}, []int{1, 1, 2, 3, 4, 4}},
		{nil, nil, nil},
		{nil, []int{0}, []int{0}},
		{[]int{0}, nil, []int{0}},
	} {
		got := mergeTwoLists(linkedlist.FromSlice(tc.list1), linkedlist.FromSlice(tc.list2)).Values()
		if !slices.Equal(got, tc.want) {
			t.Fatalf("mergeTwoLists(%v, %v) = %v, want %v", tc.list1, tc.list2, got, tc.want)
		}
	}
}
