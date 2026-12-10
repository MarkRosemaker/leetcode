// Package sumoftwointegers is LeetCode problem 371, Sum of Two Integers.
//
// Return the sum of two integers without using the operators + and -.
//
// https://leetcode.com/problems/sum-of-two-integers/
//
// Given two integers a and b, return the sum of the two integers without using the operators + and -.
//
// Constraints:
//
// - -1000 <= a, b <= 1000
package sumoftwointegers

func getSum(a, b int) int {
	// Approach: Use bitwise XOR to add without carrying and bitwise AND followed by left shift to handle the carry.
	for b != 0 {
		// a is updated to a^b (the bitwise XOR of a and b). The XOR operation effectively adds the bits of a and b without carrying any bits over.
		// b is updated to a&b<<1 (the bitwise AND of a and b, shifted left by one bit). The AND operation identifies the bits that need to be carried over, and shifting left by one bit moves the carry to the appropriate position for the next addition
		a, b = a^b, a&b<<1
	}

	return a
}
