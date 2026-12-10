// Package kthsmallestelementinabst is LeetCode problem 230, Kth Smallest Element in a BST.
//
// Return the kth smallest value (1-indexed) of all the values of the nodes in the binary search tree.
//
// https://leetcode.com/problems/kth-smallest-element-in-a-bst/
//
// Given the root of a binary search tree, and an integer k, return the k^th smallest value (1-indexed) of all the values of the nodes in the tree.
//
// Constraints:
//
// - The number of nodes in the tree is n.
// - 1 <= k <= n <= 10^4
// - 0 <= Node.val <= 10^4
//
// Follow up: If the BST is modified often (i.e., we can do insert and delete operations) and you need to find the kth smallest frequently, how would you optimize?
package kthsmallestelementinabst

import (
	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

// TreeNode is a node of a binary tree, as LeetCode defines it.
type TreeNode = binarytree.Node[int]

func kthSmallest(root *TreeNode, k int) int {
	// Approach: Use in-order traversal to visit nodes in ascending order and keep track of the k-th smallest element.
	// in order traversal
	var inorder func(n *TreeNode) int

	inorder = func(n *TreeNode) int {
		if n == nil {
			return -1 // no value to return
		}

		// traverse left subtree first, contains smaller values
		if v := inorder(n.Left); k == 1 && v > -1 {
			return v
		}

		if k == 1 {
			return n.Val // smallest value found
		}

		// decrement k for each node, before traversing larger values
		k--

		return inorder(n.Right)
	}

	return inorder(root)
}
