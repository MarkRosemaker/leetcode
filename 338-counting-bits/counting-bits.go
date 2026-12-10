// Package countingbits is LeetCode problem 338, Counting Bits.
//
// Return an array where each element is the number of 1's in the binary representation of the corresponding index.
//
// https://leetcode.com/problems/counting-bits/
//
// Given an integer n, return an array ans of length n + 1 such that for each i (0 <= i <= n), ans[i] is the number of 1's in the binary representation of i.
//
// Do not solve it with built-in functions (i.e., like __builtin_popcount in C++).
//
// Constraints:
//
// - 0 <= n <= 10^5
//
// Follow up:
//
// - It is very easy to come up with a solution with a runtime of O(n log n). Can you do it in linear time O(n) and possibly in a single pass?
package countingbits

func countBits(n int) []int {
	// Approach: Use dynamic programming by leveraging previously computed results for the number of 1's.
	ans := make([]int, n+1)

	for i := range n + 1 {
		// leverage previously computed results for the number of 1's
		ans[i] = ans[i>>1] + (i & 1)
	}

	return ans
}
