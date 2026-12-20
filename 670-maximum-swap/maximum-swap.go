// Package maximumswap is LeetCode problem 670, Maximum Swap.
//
// Return the maximum number obtained by swapping two digits of num at most once.
//
// https://leetcode.com/problems/maximum-swap/
//
// You are given an integer num. You can swap two digits at most once to get the maximum valued number.
//
// Return the maximum valued number you can get.
//
// Constraints:
//
// - 0 <= num <= 10^8
package maximumswap

import (
	"math"
)

func maximumSwap(num int) int {
	// Approach: Split into digits, track the index of the largest digit to the right of each, and swap the first digit smaller than it.
	// Create an array to store the digits of the number
	numDigits := int(math.Log10(float64(num))) + 1
	digits := make([]int, numDigits)

	maxDigit := -1
	maxDigitIdx := -1
	maxDigitIdxSoFar := make([]int, numDigits)

	for i := numDigits - 1; num > 0; i-- {
		digits[i] = num % 10
		num /= 10

		if digits[i] > maxDigit {
			maxDigit = digits[i]
			maxDigitIdx = i
		}

		maxDigitIdxSoFar[i] = maxDigitIdx
	}

	for i := range numDigits {
		if i < maxDigitIdxSoFar[i] && digits[i] < digits[maxDigitIdxSoFar[i]] {
			// Swap the digits because we found a larger digit further in the number
			// than the current digit
			digits[i], digits[maxDigitIdxSoFar[i]] = digits[maxDigitIdxSoFar[i]], digits[i]
			break
		}
	}

	// Convert the digits back to an integer
	// and return the result
	res := 0
	for _, digit := range digits {
		res = res*10 + digit
	}

	return res
}
