// Package longestcommonsubsequence is LeetCode problem 1143, Longest Common Subsequence.
//
// Return the length of the longest common subsequence of two strings.
//
// https://leetcode.com/problems/longest-common-subsequence/
//
// Given two strings text1 and text2, return the length of their longest common subsequence. If there is no common subsequence, return 0.
//
// A subsequence of a string is a new string generated from the original string with some characters (can be none) deleted without changing the relative order of the remaining characters.
//
// - For example, "ace" is a subsequence of "abcde".
//
// A common subsequence of two strings is a subsequence that is common to both strings.
//
// Constraints:
//
// - 1 <= text1.length, text2.length <= 1000
// - text1 and text2 consist of only lowercase English characters.
package longestcommonsubsequence

func longestCommonSubsequence(text1, text2 string) int {
	// Approach: Use dynamic programming with two arrays to store the lengths of longest common subsequences.
	// make sure text1 is shorter
	if len(text1) > len(text2) {
		text1, text2 = text2, text1
	}

	m := len(text1)
	prev := make([]int, m+1)
	curr := make([]int, m+1)

	bytes1 := []byte(text1)
	for _, b1 := range []byte(text2) {
		for j, b2 := range bytes1 {
			if b1 == b2 {
				curr[j+1] = prev[j] + 1
			} else {
				curr[j+1] = max(prev[j+1], curr[j])
			}
		}

		curr, prev = prev, curr
	}

	return prev[m]
}

func longestCommonSubsequence2(text1, text2 string) int {
	m, n := len(text1), len(text2)

	// construct a matrix of results
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}

	for i := range m {
		for j := range n {
			if text1[i] == text2[j] {
				// we can extend the subsequence
				dp[i+1][j+1] = dp[i][j] + 1
			} else {
				dp[i+1][j+1] = max(dp[i][j+1], dp[i+1][j])
			}
		}
	}

	return dp[m][n]
}
