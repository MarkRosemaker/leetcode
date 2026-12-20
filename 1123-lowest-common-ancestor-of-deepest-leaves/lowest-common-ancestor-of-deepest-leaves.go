// Package lowestcommonancestorofdeepestleaves is LeetCode problem 1123, Lowest Common Ancestor of Deepest Leaves.
//
// Return the lowest common ancestor of the deepest leaves of a binary tree.
//
// https://leetcode.com/problems/lowest-common-ancestor-of-deepest-leaves/
//
// Given the root of a binary tree, return the lowest common ancestor of its deepest leaves.
//
// Recall that:
//
// - The node of a binary tree is a leaf if and only if it has no children
// - The depth of the root of the tree is 0. if the depth of a node is d, the depth of each of its children is d + 1.
// - The lowest common ancestor of a set S of nodes, is the node A with the largest depth such that every node in S is in the subtree with root A.
//
// Constraints:
//
// - The number of nodes in the tree will be in the range [1, 1000].
// - 0 <= Node.val <= 1000
// - The values of the nodes in the tree are unique.
//
// Note: This question is the same as 865: https://leetcode.com/problems/smallest-subtree-with-all-the-deepest-nodes/
package lowestcommonancestorofdeepestleaves

import (
	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

// TreeNode is a node of a binary tree, as LeetCode defines it.
type TreeNode = binarytree.Node[int]

func lcaDeepestLeaves(n *TreeNode) *TreeNode {
	// Approach: Recurse returning each subtree's depth and LCA, keeping the node itself when both sides are equally deep.
	res, _ := findLCAWithDepth(n)
	return res
}

// Helper function to find the lowest common ancestor and its depth.
func findLCAWithDepth(n *TreeNode) (*TreeNode, int) {
	if n == nil {
		return nil, -1
	}

	leftLCA, leftDepth := findLCAWithDepth(n.Left)
	rightLCA, rightDepth := findLCAWithDepth(n.Right)

	switch {
	case leftDepth == rightDepth:
		// this node is lowest common ancestor of deepest leaves
		return n, leftDepth + 1
	case leftDepth > rightDepth:
		// ignore more shallow right tree
		return leftLCA, leftDepth + 1
	default:
		// ignore more shallow left tree
		return rightLCA, rightDepth + 1
	}
}
