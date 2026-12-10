// Package constructbinarytreefrompreorderandinordertraversal is LeetCode problem 105, Construct Binary Tree from Preorder and Inorder Traversal.
//
// Construct a binary tree from its preorder and inorder traversal arrays.
//
// https://leetcode.com/problems/construct-binary-tree-from-preorder-and-inorder-traversal/
//
// Given two integer arrays preorder and inorder where preorder is the preorder traversal of a binary tree and inorder is the inorder traversal of the same tree, construct and return the binary tree.
//
// Constraints:
//
// - 1 <= preorder.length <= 3000
// - inorder.length == preorder.length
// - -3000 <= preorder[i], inorder[i] <= 3000
// - preorder and inorder consist of unique values.
// - Each value of inorder also appears in preorder.
// - preorder is guaranteed to be the preorder traversal of the tree.
// - inorder is guaranteed to be the inorder traversal of the tree.
package constructbinarytreefrompreorderandinordertraversal

import (
	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

// TreeNode is a node of a binary tree, as LeetCode defines it.
type TreeNode = binarytree.Node[int]

func buildTree(preorder, inorder []int) *TreeNode {
	// Approach: Use a depth-first search (DFS) approach with indices to build the tree from preorder and inorder arrays.
	// create a map to quickly find the index of the value in the inorder array
	idxOf := map[int]int{}
	for i, x := range inorder {
		idxOf[x] = i
	}

	// i: current index in the preorder array
	// j: starting index in the inorder array
	// n: number of nodes in the current subtree
	var dfs func(i, j, n int) *TreeNode

	dfs = func(i, j, n int) *TreeNode {
		if n < 1 {
			return nil // no nodes left
		}

		v := preorder[i]
		k := idxOf[v]

		// number of nodes in the left subtree is difference of indices in the inorder array
		numLeft := k - j

		return &TreeNode{
			Val: v,
			// move on to next node in the preorder array
			Left: dfs(i+1, j, numLeft),
			// move to the starting index for the right subtree in the preorder array (skip over the left subtree)
			// move on to next node in the inorder array
			// number of nodes is n minus root node minus the nodes in the left subtree
			Right: dfs(i+1+numLeft, k+1, n-1-numLeft),
		}
	}

	return dfs(0, 0, len(preorder))
}
