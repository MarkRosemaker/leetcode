// Package invertbinarytree is LeetCode problem 226, Invert Binary Tree.
//
// Return the root of the inverted binary tree.
//
// https://leetcode.com/problems/invert-binary-tree/
//
// Given the root of a binary tree, invert the tree, and return its root.
//
// Constraints:
//
// - The number of nodes in the tree is in the range [0, 100].
// - -100 <= Node.val <= 100
package invertbinarytree

import "github.com/MarkRosemaker/leetcode-ds/binarytree"

// TreeNode is a node of a binary tree, as LeetCode defines it.
type TreeNode = binarytree.Node[int]

func invertTree(root *TreeNode) *TreeNode {
	// Approach: Recursively swap the left and right children of each node.
	if root == nil {
		return nil
	}

	root.Left, root.Right = invertTree(root.Right), invertTree(root.Left)

	return root
}
