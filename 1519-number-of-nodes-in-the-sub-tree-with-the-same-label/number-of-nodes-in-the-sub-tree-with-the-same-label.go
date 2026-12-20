// Package numberofnodesinthesubtreewiththesamelabel is LeetCode problem 1519, Number of Nodes in the Sub-Tree With the Same Label.
//
// Return, for each node of a tree, how many nodes in its subtree share its label.
//
// https://leetcode.com/problems/number-of-nodes-in-the-sub-tree-with-the-same-label/
//
// You are given a tree (i.e. a connected, undirected graph that has no cycles) consisting of n nodes numbered from 0 to n - 1 and exactly n - 1 edges. The root of the tree is the node 0, and each node of the tree has a label which is a lower-case character given in the string labels (i.e. The node with the number i has the label labels[i]).
//
// The edges array is given on the form edges[i] = [a_i, b_i], which means there is an edge between nodes a_i and b_i in the tree.
//
// Return an array of size n where ans[i] is the number of nodes in the subtree of the i^th node which have the same label as node i.
//
// A subtree of a tree T is the tree consisting of a node in T and all of its descendant nodes.
//
// Constraints:
//
// - 1 <= n <= 10^5
// - edges.length == n - 1
// - edges[i].length == 2
// - 0 <= a_i, b_i < n
// - a_i != b_i
// - labels.length == n
// - labels is consisting of only of lowercase English letters.
package numberofnodesinthesubtreewiththesamelabel

const numLetters = 'z' - 'a' + 1

func countSubTrees(n int, edges [][]int, labels string) []int {
	// Approach: Use DFS with a global label count, taking the count's increase for a node's label across its subtree as the answer.
	// Construct the graph,
	// with node[i] being a list of other nodes nodes[i] is connected to
	nodes := make([][]int, n)
	for _, edge := range edges {
		nodes[edge[0]] = append(nodes[edge[0]], edge[1])
		nodes[edge[1]] = append(nodes[edge[1]], edge[0])
	}

	ans := make([]int, n)
	count := [numLetters]int{}

	var dfs func(node, parent int)

	dfs = func(node, parent int) {
		label := labels[node] - 'a'

		// Record the count before we go deeper
		prev := count[label]

		// Count the label for this node
		count[label]++

		// Search all the children
		for _, child := range nodes[node] {
			if child != parent {
				dfs(child, node)
			}
		}

		// Set the answer
		ans[node] = count[label] - prev
	}

	dfs(0, -1)

	return ans
}
