// Package dividetwointegers is LeetCode problem 29, Divide Two Integers.
//
// Divide two integers without multiplication, division or mod, truncating toward zero.
//
// https://leetcode.com/problems/divide-two-integers/
//
// Given two integers dividend and divisor, divide two integers without using multiplication, division, and mod operator.
//
// The integer division should truncate toward zero, which means losing its fractional part. For example, 8.345 would be truncated to 8, and -2.7335 would be truncated to -2.
//
// Return the quotient after dividing dividend by divisor.
//
// Note: Assume we are dealing with an environment that could only store integers within the 32-bit signed integer range: [−2^31, 2^31 − 1]. For this problem, if the quotient is strictly greater than 2^31 - 1, then return 2^31 - 1, and if the quotient is strictly less than -2^31, then return -2^31.
//
// Constraints:
//
// - -2^31 <= dividend, divisor <= 2^31 - 1
// - divisor != 0
package dividetwointegers

import "math"

func divide(dividend, divisor int) int {
	// Approach: Work with absolute values, subtracting ever larger multiples of the divisor, then single divisors, and reapply the sign.
	// Handle the specific overflow edge case for the result.
	if dividend == math.MinInt32 && divisor == -1 {
		return math.MaxInt32
	}

	// Determine the sign of the result.
	neg := (dividend < 0) != (divisor < 0)

	// Convert both dividend and divisor to absolute values
	if dividend < 0 {
		dividend = -dividend
	}

	if divisor < 0 {
		divisor = -divisor
	}

	res := 0

	// Try subtracting multiples of the divisor at once.
	for factor, factoredDivisor := 1, divisor; dividend >= factoredDivisor; {
		res += factor
		dividend -= factoredDivisor

		// Increase the factoredDivisor
		factoredDivisor += divisor
		factor++
	}

	// Subtract the divisor just once each loop
	for dividend >= divisor {
		res++
		dividend -= divisor
	}

	// Apply the determined sign to the final result.
	if neg {
		return -res
	}

	return res
}
