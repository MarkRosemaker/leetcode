// Package substringmatchingpattern is LeetCode problem 3407, Substring Matching Pattern.
//
// Determine if a pattern with one '*' wildcard can be made a substring of s.
//
// https://leetcode.com/problems/substring-matching-pattern/
//
// You are given a string s and a pattern string p, where p contains exactly one '*' character.
//
// The '*' in p can be replaced with any sequence of zero or more characters.
//
// Return true if p can be made a substring of s, and false otherwise.
//
// Constraints:
//
// - 1 <= s.length <= 50
// - 1 <= p.length <= 50
// - s contains only lowercase English letters.
// - p contains only lowercase English letters and exactly one '*'
package substringmatchingpattern

import (
	"strings"
)

func hasMatch(s, p string) bool {
	// Approach: Split the pattern at the star and, for each occurrence of the prefix, check whether the suffix appears after it.
	split := strings.Split(p, "*")
	pre, post := split[0], split[1]

	preLen := len(pre)
	if preLen == 0 {
		return strings.Contains(s, post)
	}

	// loop through instances of pre
	for i := strings.Index(s, pre); i != -1; i = strings.Index(s, pre) {
		// try to find the post string in the remaining substring
		if strings.Contains(s[i+preLen:], post) {
			return true // match found
		}

		s = s[i+1:] // discard what we tested
	}

	return false
}
