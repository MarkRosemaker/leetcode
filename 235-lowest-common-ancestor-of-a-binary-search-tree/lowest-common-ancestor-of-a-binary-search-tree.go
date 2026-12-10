// Package lowestcommonancestorofabinarysearchtree is LeetCode problem 235, Lowest Common Ancestor of a Binary Search Tree.
//
// Return the lowest common ancestor (LCA) node of two given nodes in a binary search tree (BST).
//
// https://leetcode.com/problems/lowest-common-ancestor-of-a-binary-search-tree/
//
// Given a binary search tree (BST), find the lowest common ancestor (LCA) node of two given nodes in the BST.
//
// According to the definition of LCA on Wikipedia (https://en.wikipedia.org/wiki/Lowest_common_ancestor): “The lowest common ancestor is defined between two nodes p and q as the lowest node in T that has both p and q as descendants (where we allow a node to be a descendant of itself).”
//
// Constraints:
//
// - The number of nodes in the tree is in the range [2, 10^5].
// - -10^9 <= Node.val <= 10^9
// - All Node.val are unique.
// - p != q
// - p and q will exist in the BST.
package lowestcommonancestorofabinarysearchtree

import (
	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

// TreeNode is a node of a binary tree, as LeetCode defines it.
type TreeNode = binarytree.Node[int]

func lowestCommonAncestor(n, p, q *TreeNode) *TreeNode {
	// Approach: Use the properties of BST to traverse the tree and find the lowest common ancestor.
	for {
		switch {
		case p.Val < n.Val && q.Val < n.Val:
			n = n.Left // go left since both p and q have lower values
		case p.Val > n.Val && q.Val > n.Val:
			n = n.Right // go right since both p and q have higher values
		default:
			return n // n is in between p and q, got the LCA
		}
	}
}
