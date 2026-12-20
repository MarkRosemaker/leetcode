// Package maximumsumofsubsequencewithnonadjacentelements is LeetCode problem 3165, Maximum Sum of Subsequence With Non-adjacent Elements.
//
// Return the sum over all queries of the maximum sum of a subsequence without adjacent elements, after each update.
//
// https://leetcode.com/problems/maximum-sum-of-subsequence-with-non-adjacent-elements/
//
// You are given an array nums consisting of integers. You are also given a 2D array queries, where queries[i] = [pos_i, x_i].
//
// For query i, we first set nums[pos_i] equal to x_i, then we calculate the answer to query i which is the maximum sum of a subsequence of nums where no two adjacent elements are selected.
//
// Return the sum of the answers to all queries.
//
// Since the final answer may be very large, return it modulo 10^9 + 7.
//
// A subsequence is an array that can be derived from another array by deleting some or no elements without changing the order of the remaining elements.
//
// Constraints:
//
// - 1 <= nums.length <= 5 * 10^4
// - -10^5 <= nums[i] <= 10^5
// - 1 <= queries.length <= 5 * 10^4
// - queries[i] == [pos_i, x_i]
// - 0 <= pos_i <= nums.length - 1
// - -10^5 <= x_i <= 10^5
package maximumsumofsubsequencewithnonadjacentelements

const divisor int = 1e9 + 7

// SegmentTree holds the best sums of non-adjacent elements, for ranges of the array.
type SegmentTree struct {
	tree []*Node
}

// Node represents a node in a segment tree.
type Node struct {
	start, end int // The range [start, end] that this node covers in the array
	// Maximum sum of subsequence where neither the left nor the right boundary is included
	s00 int
	//  Maximum sum of subsequence where the left boundary is excluded, but the right boundary is included
	s01 int
	// Maximum sum of subsequence where the left boundary is included, but the right boundary is excluded
	s10 int
	// Maximum sum of subsequence where both the left and right boundaries are included
	s11 int
}

// NewSegmentTree returns a segment tree over n elements.
func NewSegmentTree(n int) *SegmentTree {
	// Allocate memory for up to 4*n nodes
	tree := &SegmentTree{tree: make([]*Node, n*4)}
	// Build the tree starting from the root (node index 1)
	tree.build(1, 1, n)
	return tree
}

func (st *SegmentTree) build(node, start, end int) {
	st.tree[node] = &Node{start: start, end: end}
	if start == end {
		// Base case: If the range represents a single element, no further splitting is needed
		return
	}

	// Calculate the midpoint of the range
	mid := (start + end) / 2

	// Recursively build the left and right child
	st.build(2*node, start, mid)
	st.build(2*node+1, mid+1, end)
}

// Function to "merge" two child nodes into the parent node.
func (st *SegmentTree) pushup(node int) {
	// Get the left and right child nodes
	left := st.tree[2*node]
	right := st.tree[2*node+1]

	// Merge the values from the left and right children into the current node
	st.tree[node].s00 = max(left.s00+right.s10, left.s01+right.s00)
	st.tree[node].s01 = max(left.s00+right.s11, left.s01+right.s01)
	st.tree[node].s10 = max(left.s10+right.s10, left.s11+right.s00)
	st.tree[node].s11 = max(left.s10+right.s11, left.s11+right.s01)
}

// Function to modify a specific element in the array and update the segment tree.
func (st *SegmentTree) modify(node, pos, x int) {
	if st.tree[node].start == st.tree[node].end {
		// Base case: If the range represents a single element, update its value
		// Update the s11 value (max sum for a single element is either 0 or the element itself)
		st.tree[node].s11 = max(0, x)
		return
	}

	// Calculate the midpoint of the current range
	mid := (st.tree[node].start + st.tree[node].end) / 2
	if pos <= mid {
		st.modify(2*node, pos, x)
	} else {
		st.modify(2*node+1, pos, x)
	}

	// After modifying the child, update the current node
	st.pushup(node)
}

func maximumSumSubsequence(nums []int, queries [][]int) int {
	// Approach: Use a segment tree whose nodes keep the best non-adjacent sum for each choice of including their endpoints, updated per query.
	tree := NewSegmentTree(len(nums))
	for pos, x := range nums {
		tree.modify(1, pos+1, x)
	}

	sum := 0
	for _, query := range queries {
		pos, x := query[0], query[1]
		tree.modify(1, pos+1, x)
		sum += tree.tree[1].s11
		sum %= divisor
	}

	return sum
}
