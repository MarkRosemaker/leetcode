// Package validatebinarysearchtree is LeetCode problem 98, Validate Binary Search Tree.
//
// Determine if a binary tree is a valid binary search tree (BST).
//
// https://leetcode.com/problems/validate-binary-search-tree/
//
// Given the root of a binary tree, determine if it is a valid binary search tree (BST).
//
// A valid BST is defined as follows:
//
// - The left subtree of a node contains only nodes with keys strictly less than the node's key.
// - The right subtree of a node contains only nodes with keys strictly greater than the node's key.
// - Both the left and right subtrees must also be binary search trees.
//
// Constraints:
//
// - The number of nodes in the tree is in the range [1, 10^4].
// - -2^31 <= Node.val <= 2^31 - 1
package validatebinarysearchtree

import (
	"math"

	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

// TreeNode is a node of a binary tree, as LeetCode defines it.
type TreeNode = binarytree.Node[int]

func isValidBST(root *TreeNode) bool {
	// Approach: Use a helper function to validate the BST by checking node values within a range.
	return valid(root, math.MinInt, math.MaxInt)
}

func valid(n *TreeNode, min, max int) bool {
	return n == nil ||
		(min < n.Val && n.Val < max &&
			// The left subtree of a node contains only nodes with keys less than the node's key.
			valid(n.Left, min, n.Val) &&
			// The right subtree of a node contains only nodes with keys greater than the node's key.
			valid(n.Right, n.Val, max))
}
