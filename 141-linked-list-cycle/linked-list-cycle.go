// Package linkedlistcycle is LeetCode problem 141, Linked List Cycle.
//
// Determine if a linked list has a cycle.
//
// https://leetcode.com/problems/linked-list-cycle/
//
// Given head, the head of a linked list, determine if the linked list has a cycle in it.
//
// There is a cycle in a linked list if there is some node in the list that can be reached again by continuously following the next pointer. Internally, pos is used to denote the index of the node that tail's next pointer is connected to. Note that pos is not passed as a parameter.
//
// Return true if there is a cycle in the linked list. Otherwise, return false.
//
// Constraints:
//
// - The number of the nodes in the list is in the range [0, 10^4].
// - -10^5 <= Node.val <= 10^5
// - pos is -1 or a valid index in the linked-list.
//
// Follow up: Can you solve it using O(1) (i.e. constant) memory?
package linkedlistcycle

import "github.com/MarkRosemaker/leetcode-ds/linkedlist"

// ListNode is a node of a singly linked list, as LeetCode defines it.
type ListNode = linkedlist.Node[int]

func hasCycle(head *ListNode) bool {
	// Approach: Use two pointers moving at different speeds to detect a cycle.
	// use two pointers
	p1 := head
	p2 := head

	for p1 != nil && p2 != nil { // no loop if one is nil
		// move both pointers
		p1 = p1.Next
		p2 = p2.Next

		// prevent a nil pointer issue
		if p2 == nil {
			return false
		}

		// move the second pointer one additional step
		p2 = p2.Next

		if p1 == p2 {
			return true // we found a loop
		}
	}

	return false
}
