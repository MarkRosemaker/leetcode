// Package flattenbinarytreetolinkedlist is LeetCode problem 114, Flatten Binary Tree to Linked List.
//
// Flatten a binary tree into a linked list in pre-order, using the right pointers.
//
// https://leetcode.com/problems/flatten-binary-tree-to-linked-list/
//
// Given the root of a binary tree, flatten the tree into a "linked list":
//
// - The "linked list" should use the same TreeNode class where the right child pointer points to the next node in the list and the left child pointer is always null.
// - The "linked list" should be in the same order as a pre-order traversal (https://en.wikipedia.org/wiki/Tree_traversal#Pre-order,_NLR) of the binary tree.
//
// Constraints:
//
// - The number of nodes in the tree is in the range [0, 2000].
// - -100 <= Node.val <= 100
//
// Follow up: Can you flatten the tree in-place (with O(1) extra space)?
package flattenbinarytreetolinkedlist

import "github.com/MarkRosemaker/leetcode-ds/binarytree"

// TreeNode is a node of a binary tree, as LeetCode defines it.
type TreeNode = binarytree.Node[int]

func flatten(root *TreeNode) {
	// Approach: Recursively flatten the left subtree, move it to the right, and attach the original right subtree to its tail.
	if root == nil {
		return
	}

	_ = flattenAndReturnTail(root)
}

func flattenAndReturnTail(n *TreeNode) *TreeNode {
	if n.Left == nil {
		// empty node, just return it
		if n.Right == nil {
			return n
		}

		// just a right part, flatten it
		return flattenAndReturnTail(n.Right)
	}

	// flatten the left side and get its tail
	lTail := flattenAndReturnTail(n.Left)

	// save the right node for later (since we overwrite it just below)
	originalRight := n.Right

	// move the left node to the right
	n.Right, n.Left = n.Left, nil

	if originalRight == nil {
		return lTail // there was just a left part, nothing more to do
	}

	// there was both a left and right part
	// append the original right node ot the tail of the (original) left tree
	lTail.Right = originalRight

	return flattenAndReturnTail(originalRight)
}
