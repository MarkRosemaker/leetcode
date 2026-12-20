// Package factorialtrailingzeroes is LeetCode problem 172, Factorial Trailing Zeroes.
//
// Return the number of trailing zeroes in n!.
//
// https://leetcode.com/problems/factorial-trailing-zeroes/
//
// Given an integer n, return the number of trailing zeroes in n!.
//
// Note that n! = n * (n - 1) * (n - 2) * ... * 3 * 2 * 1.
//
// Constraints:
//
// - 0 <= n <= 10^4
//
// Follow up: Could you write a solution that works in logarithmic time complexity?
package factorialtrailingzeroes

func trailingZeroes(n int) int {
	// Approach: Count the factors of 5 in n! by repeatedly dividing n by 5 and summing the quotients.
	count := 0

	// Count the number of factors of 5 in n!.
	// Each factor of 5 contributes to a trailing zero.
	// For example, in 10!, there are two factors of 5 (5 and 10),
	// which contribute to two trailing zeros (10 = 2 * 5).
	// The number of factors of 2 is always greater than the number of factors of 5,
	// so we only need to count the factors of 5.
	for n > 0 {
		n /= 5
		count += n
	}

	return count
}
