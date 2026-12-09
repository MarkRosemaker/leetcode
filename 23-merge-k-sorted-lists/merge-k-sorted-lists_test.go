package mergeksortedlists

import (
	"slices"
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/linkedlist"
)

func TestMergeKLists(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		in   [][]int
		want []int
	}{
		{[][]int{{1, 4, 5}, {1, 3, 4}, {2, 6}}, []int{1, 1, 2, 3, 4, 4, 5, 6}},
		{},
		{[][]int{{}}, nil},
		{[][]int{{1, 1, 1}, {2, 2, 2}, {3, 3, 3}}, []int{1, 1, 1, 2, 2, 2, 3, 3, 3}},
		{[][]int{{}, {}}, nil},
		{[][]int{{1, 2}, {3, 4}}, []int{1, 2, 3, 4}},
		{[][]int{{3, 4}, {1, 2}}, []int{1, 2, 3, 4}},
		{[][]int{{3, 4}, nil}, []int{3, 4}},
		{[][]int{{300, 400}, nil}, []int{300, 400}},
		{[][]int{{1}, nil}, []int{1}},
	} {
		lists := make([]*ListNode, len(tc.in))
		for i, data := range tc.in {
			lists[i] = linkedlist.FromSlice(data)
		}

		got := mergeKLists(lists).Values()
		if !slices.Equal(got, tc.want) {
			t.Fatalf("mergeKLists(%v) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
