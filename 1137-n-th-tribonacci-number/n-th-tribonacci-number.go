// Package nthtribonaccinumber is LeetCode problem 1137, N-th Tribonacci Number.
//
// Return the nth Tribonacci number.
//
// https://leetcode.com/problems/n-th-tribonacci-number/
//
// The Tribonacci sequence T_n is defined as follows:
//
// T_0 = 0, T_1 = 1, T_2 = 1, and T_(n+3) = T_n + T_(n+1) + T_(n+2) for n >= 0.
//
// Given n, return the value of T_n.
//
// Constraints:
//
// - 0 <= n <= 37
// - The answer is guaranteed to fit within a 32-bit integer, ie. answer <= 2^31 - 1.
package nthtribonaccinumber

var cache = []int{0, 1, 1}

func tribonacci(n int) int {
	// Approach: Recurse with a package-level memo slice that is appended to as each new tribonacci number is computed.
	if n < len(cache) {
		return cache[n]
	}

	// Note: Since we are evaluating tribonacci(n-3) first,
	// we are always going back as far as possible and filling the cache until
	// len(cache)==n, so that this append function will always add the element at index n.
	cache = append(cache, tribonacci(n-3)+tribonacci(n-2)+tribonacci(n-1))

	return cache[n]
}
