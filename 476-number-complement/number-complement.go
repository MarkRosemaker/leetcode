// Package numbercomplement is LeetCode problem 476, Number Complement.
//
// Return the complement of an integer, flipping every bit of its binary representation.
//
// https://leetcode.com/problems/number-complement/
//
// The complement of an integer is the integer you get when you flip all the 0's to 1's and all the 1's to 0's in its binary representation.
//
// - For example, The integer 5 is "101" in binary and its complement is "010" which is the integer 2.
//
// Given an integer num, return its complement.
//
// Constraints:
//
// - 1 <= num < 2^31
//
// Note: This question is the same as 1009: https://leetcode.com/problems/complement-of-base-10-integer/
package numbercomplement

func findComplement(num int) int {
	// Approach: Walk the bits from the lowest, adding each zero bit's place value to the result.
	// Special case: the complement of 0 is 1.
	if num == 0 {
		return 1
	}

	// For each bit in the binary representation of n, calculate its complement.
	res := 0
	for factor := 1; num > 0; num /= 2 {
		// The following is equivalent to
		// res += (1-n%2) * factor
		// i.e. flipping the bit.
		if num&1 == 0 {
			res += factor
		}

		factor <<= 1 // Move to the next bit position (multiply factor by 2).
	}

	return res
}
