// Package allpathsfromsourcetotarget is LeetCode problem 797, All Paths From Source to Target.
//
// Return all paths from node 0 to node n - 1 in a directed acyclic graph.
//
// https://leetcode.com/problems/all-paths-from-source-to-target/
//
// Given a directed acyclic graph (DAG) of n nodes labeled from 0 to n - 1, find all possible paths from node 0 to node n - 1 and return them in any order.
//
// The graph is given as follows: graph[i] is a list of all nodes you can visit from node i (i.e., there is a directed edge from node i to node graph[i][j]).
//
// Constraints:
//
// - n == graph.length
// - 2 <= n <= 15
// - 0 <= graph[i][j] < n
// - graph[i][j] != i (i.e., there will be no self-loops).
// - All the elements of graph[i] are unique.
// - The input graph is guaranteed to be a DAG.
package allpathsfromsourcetotarget

import "slices"

func allPathsSourceTarget(graph [][]int) [][]int {
	// Approach: Use DFS from node 0 along every edge, copying the path whenever it reaches the last node.
	res := [][]int{}
	lastNode := len(graph) - 1

	var dfs func(node int, path []int)

	dfs = func(node int, path []int) {
		path = append(path, node)

		if node == lastNode {
			res = append(res, slices.Clone(path))
			return
		}

		for _, child := range graph[node] {
			dfs(child, path)
		}
	}

	dfs(0, nil)

	return res
}
