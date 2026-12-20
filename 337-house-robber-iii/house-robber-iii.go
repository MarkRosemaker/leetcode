// Package houserobberiii is LeetCode problem 337, House Robber III.
//
// Return the maximum amount a thief can rob from a binary tree of houses without robbing two directly linked houses.
//
// https://leetcode.com/problems/house-robber-iii/
//
// The thief has found himself a new place for his thievery again. There is only one entrance to this area, called root.
//
// Besides the root, each house has one and only one parent house. After a tour, the smart thief realized that all houses in this place form a binary tree. It will automatically contact the police if two directly-linked houses were broken into on the same night.
//
// Given the root of the binary tree, return the maximum amount of money the thief can rob without alerting the police.
//
// Constraints:
//
// - The number of nodes in the tree is in the range [1, 10^4].
// - 0 <= Node.val <= 10^4
package houserobberiii

import "github.com/MarkRosemaker/leetcode-ds/binarytree"

// TreeNode is a node of a binary tree, as LeetCode defines it.
type TreeNode = binarytree.Node[int]

func rob(root *TreeNode) int {
	// Approach: Recurse returning the best loot with and without robbing each node, combining the children's pairs.
	return max(dfs(root))
}

func dfs(n *TreeNode) (int, int) {
	if n == nil {
		return 0, 0
	}

	leftRob, leftNoRob := dfs(n.Left)
	rightRob, rightNoRob := dfs(n.Right)

	return leftNoRob + rightNoRob + n.Val, // robber robs this house but not left and right
		max(leftRob, leftNoRob) + max(rightRob, rightNoRob) // robber does not rob this house
}
