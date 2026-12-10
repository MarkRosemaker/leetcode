// Package reversebits is LeetCode problem 190, Reverse Bits.
//
// Reverse bits of a given 32 bits unsigned integer.
//
// https://leetcode.com/problems/reverse-bits/
//
// Reverse bits of a given 32 bits signed integer.
//
// Constraints:
//
// - 0 <= n <= 2^31 - 2
// - n is even.
//
// Follow up: If this function is called many times, how would you optimize it?
package reversebits

const bits = 32

func reverseBits(num uint32) (res uint32) {
	// Approach: Use bitwise operations to reverse the bits by shifting and setting bits.
	for range bits {
		res <<= 1      // shift out one bit to the left
		res |= num & 1 // set last digit
		num >>= 1      // shift num one bit to the right
	}

	return res
}
