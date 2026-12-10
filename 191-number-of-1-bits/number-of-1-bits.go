// Package numberof1bits is LeetCode problem 191, Number of 1 Bits.
//
// Return the number of set bits (1s) in the binary representation of a given integer.
//
// https://leetcode.com/problems/number-of-1-bits/
//
// Given a positive integer n, write a function that returns the number of set bits in its binary representation (also known as the Hamming weight (http://en.wikipedia.org/wiki/Hamming_weight)).
//
// Constraints:
//
// - 1 <= n <= 2^31 - 1
//
// Follow up: If this function is called many times, how would you optimize it?
package numberof1bits

const bits = 32

func hammingWeight(num int) int {
	// Approach: Use bitwise operations to count the number of 1s in the binary representation.
	res := 0
	for range bits {
		// check if the digit is a 1
		if num&1 == 1 {
			res++
		}

		num >>= 1 // shift num one bit to the right
	}

	return res
}
