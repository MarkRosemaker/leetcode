// Package maximumdepthofbinarytree is LeetCode problem 104, Maximum Depth of Binary Tree.
//
// Return the maximum depth of a binary tree.
//
// https://leetcode.com/problems/maximum-depth-of-binary-tree/
//
// Given the root of a binary tree, return its maximum depth.
//
// A binary tree's maximum depth is the number of nodes along the longest path from the root node down to the farthest leaf node.
//
// Constraints:
//
// - The number of nodes in the tree is in the range [0, 10^4].
// - -100 <= Node.val <= 100
package maximumdepthofbinarytree

import "github.com/MarkRosemaker/leetcode-ds/binarytree"

// TreeNode is a node of a binary tree, as LeetCode defines it.
type TreeNode = binarytree.Node[int]

func maxDepth(root *TreeNode) int {
	// Approach: Use a recursive function to calculate the maximum depth of the tree.
	if root == nil {
		return 0
	}

	return 1 + max(maxDepth(root.Left), maxDepth(root.Right))
}
