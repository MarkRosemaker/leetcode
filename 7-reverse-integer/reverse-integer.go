// Package reverseinteger is LeetCode problem 7, Reverse Integer.
//
// Reverse the digits of a signed 32-bit integer, returning 0 if the result overflows.
//
// https://leetcode.com/problems/reverse-integer/
//
// Given a signed 32-bit integer x, return x with its digits reversed. If reversing x causes the value to go outside the signed 32-bit integer range [-2^31, 2^31 - 1], then return 0.
//
// Assume the environment does not allow you to store 64-bit integers (signed or unsigned).
//
// Constraints:
//
// - -2^31 <= x <= 2^31 - 1
package reverseinteger

import "math"

func reverse(x int) int {
	// Approach: Pop digits off with modulo and push them onto the result, returning 0 if the result leaves the 32-bit range.
	res := 0
	for x != 0 {
		res = res*10 + x%10
		x /= 10
	}

	if res < math.MinInt32 || res > math.MaxInt32 {
		return 0
	}

	return res
}
