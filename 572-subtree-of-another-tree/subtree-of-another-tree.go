// Package subtreeofanothertree is LeetCode problem 572, Subtree of Another Tree.
//
// Return true if there is a subtree of root with the same structure and node values of subRoot.
//
// https://leetcode.com/problems/subtree-of-another-tree/
//
// Given the roots of two binary trees root and subRoot, return true if there is a subtree of root with the same structure and node values of subRoot and false otherwise.
//
// A subtree of a binary tree `tree` is a tree that consists of a node in tree and all of this node's descendants. The tree `tree` could also be considered as a subtree of itself.
//
// Constraints:
//
// - The number of nodes in the root tree is in the range [1, 2000].
// - The number of nodes in the subRoot tree is in the range [1, 1000].
// - -10^4 <= root.val <= 10^4
// - -10^4 <= subRoot.val <= 10^4
package subtreeofanothertree

import (
	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

// TreeNode is a node of a binary tree, as LeetCode defines it.
type TreeNode = binarytree.Node[int]

func isSubtree(root, subRoot *TreeNode) bool {
	// Approach: Traverse the main tree and check if any subtree is identical to the subRoot.
	return root != nil &&
		// Check if they are the same
		(isEqual(root, subRoot) ||
			// Check if the subRoot is a subtree of the left or right part
			isSubtree(root.Left, subRoot) || isSubtree(root.Right, subRoot))
}

func isEqual(a, b *TreeNode) bool {
	return (a == nil && b == nil) ||
		(a != nil && b != nil && a.Val == b.Val &&
			isEqual(a.Left, b.Left) && isEqual(a.Right, b.Right))
}
