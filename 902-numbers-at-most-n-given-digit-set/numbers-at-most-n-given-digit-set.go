// Package numbersatmostngivendigitset is LeetCode problem 902, Numbers At Most N Given Digit Set.
//
// Return the number of positive integers at most n that can be written using the given digits.
//
// https://leetcode.com/problems/numbers-at-most-n-given-digit-set/
//
// Given an array of digits which is sorted in non-decreasing order. You can write numbers using each digits[i] as many times as we want. For example, if digits = ['1','3','5'], we may write numbers such as '13', '551', and '1351315'.
//
// Return the number of positive integers that can be generated that are less than or equal to a given integer n.
//
// Constraints:
//
// - 1 <= digits.length <= 9
// - digits[i].length == 1
// - digits[i] is a digit from '1' to '9'.
// - All the values in digits are unique.
// - digits is sorted in non-decreasing order.
// - 1 <= n <= 10^9
package numbersatmostngivendigitset

import "strconv"

func atMostNGivenDigitSet(digits []string, n int) int {
	// Approach: Count all shorter numbers with powers of the digit count, then walk n's digits, adding combinations for each smaller digit.
	// Precompute the length of n and convert n to a digit slice
	nStr := strconv.Itoa(n)
	numDigitsMax := len(nStr)

	total := 0

	// Precompute powers of len(digits) for fast calculation
	// and count all numbers with fewer digits than n
	pow := make([]int, numDigitsMax+1)
	pow[0] = 1
	for i := 1; i < numDigitsMax; i++ {
		pow[i] = pow[i-1] * len(digits)
		total += pow[i]
	}

	// Count numbers with the same number of digits as n
N:
	for i := range numDigitsMax {
		// For each digit position, try all available digits
		for _, d := range digits {
			if d[0] < nStr[i] {
				// If the digit is less than the current digit of n,
				// all combinations for the remaining positions are valid
				total += pow[numDigitsMax-i-1]
				continue
			}

			if d[0] == nStr[i] {
				// If the digit matches, move to the next digit position
				continue N
			}

			// If the digit is greater, no valid numbers can be formed in this branch
			break
		}

		// If no digit matched nStr[i], return the total so far
		return total
	}

	// If all digits matched, include n itself as a valid number
	return total + 1
}
