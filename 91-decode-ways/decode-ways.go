// Package decodeways is LeetCode problem 91, Decode Ways.
//
// Return the number of ways a string of digits can be decoded into letters using a given mapping.
//
// https://leetcode.com/problems/decode-ways/
//
// You have intercepted a secret message encoded as a string of numbers. The message is decoded via the following mapping:
//
// "1" -> 'A'
// "2" -> 'B'
// ...
// "25" -> 'Y'
// "26" -> 'Z'
//
// However, while decoding the message, you realize that there are many different ways you can decode the message because some codes are contained in other codes ("2" and "5" vs "25").
//
// For example, "11106" can be decoded into:
//
// - "AAJF" with the grouping (1, 1, 10, 6)
// - "KJF" with the grouping (11, 10, 6)
// - The grouping (1, 11, 06) is invalid because "06" is not a valid code (only "6" is valid).
//
// Note: there may be strings that are impossible to decode.
//
// Given a string s containing only digits, return the number of ways to decode it. If the entire string cannot be decoded in any valid way, return 0.
//
// The test cases are generated so that the answer fits in a 32-bit integer.
//
// Constraints:
//
// - 1 <= s.length <= 100
// - s contains only digits and may contain leading zero(s).
package decodeways

import "slices"

func numDecodings(s string) int {
	// Approach: Use dynamic programming to count the number of ways to decode the string.
	n := len(s)
	dp := make([]int, n+1)
	dp[n] = 1

	for i, c := range slices.Backward([]byte(s)) {
		if c == '0' {
			dp[i] = 0 // no encoding starts with a 0
			continue
		}

		// we at least have one way to encode: the number and the rest
		dp[i] = dp[i+1]
		if i < n-1 && (c == '1' || c == '2' && s[i+1] <= '6') {
			// we can encode two numbers (between 10 and 26) and the rest
			dp[i] += dp[i+2]
		}
	}

	return dp[0]
}
