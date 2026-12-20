// Package regularexpressionmatching is LeetCode problem 10, Regular Expression Matching.
//
// Match a string against a pattern with support for '.' and '*'.
//
// https://leetcode.com/problems/regular-expression-matching/
//
// Given an input string s and a pattern p, implement regular expression matching with support for '.' and '*' where:
//
// - '.' Matches any single character.
// - '*' Matches zero or more of the preceding element.
//
// Return a boolean indicating whether the matching covers the entire input string (not partial).
//
// Constraints:
//
// - 1 <= s.length <= 20
// - 1 <= p.length <= 20
// - s contains only lowercase English letters.
// - p contains only lowercase English letters, '.', and '*'.
// - It is guaranteed for each appearance of the character '*', there will be a previous valid character to match.
package regularexpressionmatching

func isMatch(s, p string) bool {
	// Approach: Use a 2D DP table of whether each prefix of the string matches each prefix of the pattern, treating '*' as zero or more repeats.
	m := len(s)
	n := len(p)

	// construct matrix of booleans to track matches
	// dp[i][j] indicates whether the substring s[:i] matches the sub-pattern p[:j]
	dp := make([][]bool, m+1)
	for i := range m + 1 {
		dp[i] = make([]bool, n+1)
	}

	dp[0][0] = true // empty pattern matches empty string

	// i == 0
	for j := range n {
		if p[j] == '*' && dp[0][j-1] {
			dp[0][j+1] = true // '*' stands for zero occurrence of the preceding element
		}
	}

	for i := 1; i <= m; i++ {
		for j := range n {
			if p[j] == '*' {
				// '*' can match zero or more of the preceding element
				if dp[i][j-1] || // zero occurrence of the preceding element
					// one or more occurrence of the preceding element
					((s[i-1] == p[j-1] || p[j-1] == '.') &&
						dp[i-1][j+1]) { // the next pattern character matches
					dp[i][j+1] = true
				}
			} else if dp[i-1][j] && (s[i-1] == p[j] || p[j] == '.') {
				// current characters match
				dp[i][j+1] = true
			}
		}
	}

	return dp[m][n] // the entire string matches the entire pattern
}
