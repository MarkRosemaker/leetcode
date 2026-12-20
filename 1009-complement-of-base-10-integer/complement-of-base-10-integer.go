// Package complementofbase10integer is LeetCode problem 1009, Complement of Base 10 Integer.
//
// Return the complement of an integer, flipping every bit of its binary representation.
//
// https://leetcode.com/problems/complement-of-base-10-integer/
//
// The complement of an integer is the integer you get when you flip all the 0's to 1's and all the 1's to 0's in its binary representation.
//
// - For example, The integer 5 is "101" in binary and its complement is "010" which is the integer 2.
//
// Given an integer n, return its complement.
//
// Constraints:
//
// - 0 <= n < 10^9
//
// Note: This question is the same as 476: https://leetcode.com/problems/number-complement/
package complementofbase10integer

func bitwiseComplement(n int) int {
	// Approach: Walk the bits from least significant, adding the place value to the result for every zero bit.
	// Special case: the complement of 0 is 1.
	if n == 0 {
		return 1
	}

	// For each bit in the binary representation of n, calculate its complement.
	res := 0
	for factor := 1; n > 0; n /= 2 {
		// The following is equivalent to
		// res += (1-n%2) * factor
		// i.e. flipping the bit.
		if n&1 == 0 {
			res += factor
		}

		factor <<= 1 // Move to the next bit position (multiply factor by 2).
	}

	return res
}
