package numberofnodesinthesubtreewiththesamelabel

import (
	"slices"
	"testing"
)

func TestCountSubTrees(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		n      int
		edges  [][]int
		labels string
		want   []int
	}{
		// Node 0 has label 'a' and its sub-tree has node 2 with label 'a' as well, thus the answer is 2. Notice that any node is part of its sub-tree.
		// Node 1 has a label 'b'. The sub-tree of node 1 contains nodes 1,4 and 5, as nodes 4 and 5 have different labels than node 1, the answer is just 1 (the node itself).
		{7, [][]int{{0, 1}, {0, 2}, {1, 4}, {1, 5}, {2, 3}, {2, 6}}, "abaedcd", []int{2, 1, 1, 1, 1, 1, 1}},
		// The sub-tree of node 2 contains only node 2, so the answer is 1.
		// The sub-tree of node 3 contains only node 3, so the answer is 1.
		// The sub-tree of node 1 contains nodes 1 and 2, both have label 'b', thus the answer is 2.
		// The sub-tree of node 0 contains nodes 0, 1, 2 and 3, all with label 'b', thus the answer is 4.
		{4, [][]int{{0, 1}, {1, 2}, {0, 3}}, "bbbb", []int{4, 2, 1, 1}},
		{5, [][]int{{0, 1}, {0, 2}, {1, 3}, {0, 4}}, "aabab", []int{3, 2, 1, 1, 1}},
		{6, [][]int{{0, 1}, {0, 2}, {1, 3}, {3, 4}, {4, 5}}, "cbabaa", []int{1, 2, 1, 1, 2, 1}},
		{7, [][]int{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 5}, {5, 6}}, "aaabaaa", []int{6, 5, 4, 1, 3, 2, 1}},

		{4, [][]int{{0, 2}, {0, 3}, {1, 2}}, "aeed", []int{1, 1, 2, 1}},
	} {
		if got := countSubTrees(tc.n, tc.edges, tc.labels); !slices.Equal(got, tc.want) {
			t.Fatalf("countSubTrees(%v, %v, %q) = %v, want %v", tc.n, tc.edges, tc.labels, got, tc.want)
		}
	}
}
