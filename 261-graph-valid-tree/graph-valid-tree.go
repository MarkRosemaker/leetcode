// Package graphvalidtree is LeetCode problem 261, Graph Valid Tree.
//
// Determine if the edges of an undirected graph make up a valid tree.
//
// https://leetcode.com/problems/graph-valid-tree/
//
// You have a graph of n nodes labeled from 0 to n - 1. You are given an integer n and a list of edges where edges[i] = [a_i, b_i] indicates that there is an undirected edge between nodes a_i and b_i in the graph.
//
// Return true if the edges of the given graph make up a valid tree, and false otherwise.
//
// Constraints:
//
// - 1 <= n <= 2000
// - 0 <= edges.length <= 5000
// - edges[i].length == 2
// - 0 <= a_i, b_i < n
// - a_i != b_i
// - There are no self-loops or repeated edges.
package graphvalidtree

func validTree(n int, edges [][]int) bool {
	// Approach: Check that there are n-1 edges, then DFS from node 0 to detect a cycle and confirm that every node is reached.
	// tree:
	// - connected
	// - no cycle

	// A valid tree always has one less edge than nodes.
	// If there are too many edges, there is a cycle,
	// if there are too few edges, the graph is not connected.
	if len(edges) != n-1 {
		return false
	}

	// record all adjacent nodes (neighbors)
	adj := make([][]int, n)
	for _, e := range edges {
		// edge from a to b
		a, b := e[0], e[1]
		adj[a] = append(adj[a], b)
		adj[b] = append(adj[b], a)
	}

	// check if the tree is connected by keeping track of visited nodes
	visited := make([]bool, n)
	numVisited := 0

	var hasCycle func(node, prev int) bool

	hasCycle = func(node, prev int) bool {
		if visited[node] {
			return true // cycle detected
		}

		visited[node] = true
		numVisited++

		for _, c := range adj[node] {
			if c == prev {
				continue // skip the node we came from
			}

			if hasCycle(c, node) {
				return true
			}
		}

		return false
	}

	// check cycle starting with the first node, count number of nodes visited
	return !hasCycle(0, -1) &&
		// check if we visited all nodes
		numVisited == n

	// Note: Just checking for connectedness would actually suffice (numVisited == n),
	// because a connected graph with the right number of edges can't have a cycle.
	// So the following would still work:
	// _ = hasCycle(0, -1)
	// return numVisited == n
}
