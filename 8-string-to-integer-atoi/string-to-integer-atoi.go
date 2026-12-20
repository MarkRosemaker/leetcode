// Package stringtointegeratoi is LeetCode problem 8, String to Integer (atoi).
//
// Convert a string to a 32-bit signed integer the way C's atoi does.
//
// https://leetcode.com/problems/string-to-integer-atoi/
//
// Implement the myAtoi(string s) function, which converts a string to a 32-bit signed integer.
//
// The algorithm for myAtoi(string s) is as follows:
//
// 1. Whitespace: Ignore any leading whitespace (" ").
// 2. Signedness: Determine the sign by checking if the next character is '-' or '+', assuming positivity if neither present.
// 3. Conversion: Read the integer by skipping leading zeros until a non-digit character is encountered or the end of the string is reached. If no digits were read, then the result is 0.
// 4. Rounding: If the integer is out of the 32-bit signed integer range [-2^31, 2^31 - 1], then round the integer to remain in the range. Specifically, integers less than -2^31 should be rounded to -2^31, and integers greater than 2^31 - 1 should be rounded to 2^31 - 1.
//
// Return the integer as the final result.
//
// Note: You must not use any built-in library function that converts a string to a number (for example, atoi, stoi, Integer.parseInt, int(), parseInt, Number()). Perform the conversion manually.
//
// Constraints:
//
// - 0 <= s.length <= 200
// - s consists of English letters (lower-case and upper-case), digits (0 - 9), ' ', '+', '-', and '.'.
package stringtointegeratoi

import (
	"math"
	"strings"
)

func myAtoi(s string) int {
	// Approach: Skip leading spaces, read an optional sign, then accumulate digits and clamp as soon as the value leaves the 32-bit range.
	// Whitespace: Ignore any leading whitespace (" ").
	i := strings.IndexFunc(s, func(r rune) bool { return r != ' ' })
	if i == -1 {
		return 0
	}

	// Signedness: Determine the sign by checking if the next character is '-' or '+', assuming positivity if neither present.
	isNegative := s[i] == '-'
	switch s[i] {
	case '-', '+':
		i++
	}

	// Conversion: Read the integer by skipping leading zeros until a non-digit character is encountered or the end of the string is reached. If no digits were read, then the result is 0.
	res := 0
	for _, r := range s[i:] {
		if r < '0' || '9' < r {
			return res
		}

		res *= 10
		if isNegative {
			res -= int(r - '0')

			// Rounding: If the integer is out of the 32-bit signed integer range [-2^(31), 2^(31) - 1], then round the integer to remain in the range. Specifically, integers less than -2^(31) should be rounded to -2^(31), and integers greater than 2^(31) - 1 should be rounded to 2^(31) - 1.
			// Return the integer as the final result.
			if res < math.MinInt32 {
				return math.MinInt32
			}

			continue
		}

		res += int(r - '0')

		if res > math.MaxInt32 {
			return math.MaxInt32
		}
	}

	return res
}
