package linkedlistcycle

import (
	"testing"
)

func TestHasCycle(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nodeVals []int
		pos      int
	}{
		// Explanation: There is a cycle in the linked list, where the tail connects to the 1st node (0-indexed).
		{[]int{3, 2, 0, -4}, 1},
		// Explanation: There is a cycle in the linked list, where the tail connects to the 0th node.
		{[]int{1, 2}, 0},
		// Explanation: There is no cycle in the linked list.
		{[]int{1}, -1},
		{[]int{1, 2}, -1},
		{[]int{}, -1},
	} {
		nodes := make([]*ListNode, len(tc.nodeVals))
		for i := 0; i < len(tc.nodeVals); i++ {
			nodes[i] = &ListNode{Val: tc.nodeVals[i]}

			if i > 0 {
				nodes[i-1].Next = nodes[i]
			}
		}

		want := false
		if tc.pos >= 0 {
			// set the selected node as next of the tail
			nodes[len(nodes)-1].Next = nodes[tc.pos]
			want = true
		}

		var head *ListNode
		if len(nodes) > 0 {
			head = nodes[0]
		}

		if got := hasCycle(head); got != want {
			t.Fatalf("hasCycle(%v with pos %d) = %v, want %v", tc.nodeVals, tc.pos, got, want)
		}
	}
}
