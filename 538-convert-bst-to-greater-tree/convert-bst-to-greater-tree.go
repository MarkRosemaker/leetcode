// Package convertbsttogreatertree is LeetCode problem 538, Convert BST to Greater Tree.
//
// Convert a binary search tree so that every key becomes itself plus the sum of all greater keys.
//
// https://leetcode.com/problems/convert-bst-to-greater-tree/
//
// Given the root of a Binary Search Tree (BST), convert it to a Greater Tree such that every key of the original BST is changed to the original key plus the sum of all keys greater than the original key in BST.
//
// As a reminder, a binary search tree is a tree that satisfies these constraints:
//
// - The left subtree of a node contains only nodes with keys less than the node's key.
// - The right subtree of a node contains only nodes with keys greater than the node's key.
// - Both the left and right subtrees must also be binary search trees.
//
// Constraints:
//
// - The number of nodes in the tree is in the range [0, 10^4].
// - -10^4 <= Node.val <= 10^4
// - All the values in the tree are unique.
// - root is guaranteed to be a valid binary search tree.
//
// Note: This question is the same as 1038: https://leetcode.com/problems/binary-search-tree-to-greater-sum-tree/
package convertbsttogreatertree

import "github.com/MarkRosemaker/leetcode-ds/binarytree"

// TreeNode is a node of a binary tree, as LeetCode defines it.
type TreeNode = binarytree.Node[int]

func convertBST(root *TreeNode) *TreeNode {
	// Approach: Traverse in reverse in-order, right then node then left, replacing each value with the running sum.
	sum := 0

	var dfs func(n *TreeNode)

	dfs = func(n *TreeNode) {
		if n == nil {
			return
		}

		// Go to the right until we can't go further
		dfs(n.Right)

		// Process the current element
		sum += n.Val
		n.Val = sum

		// Explore left part
		dfs(n.Left)
	}

	dfs(root)

	return root
}
