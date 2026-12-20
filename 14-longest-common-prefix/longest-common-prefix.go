// Package longestcommonprefix is LeetCode problem 14, Longest Common Prefix.
//
// Find the longest common prefix of an array of strings.
//
// https://leetcode.com/problems/longest-common-prefix/
//
// Write a function to find the longest common prefix string amongst an array of strings.
//
// If there is no common prefix, return an empty string "".
//
// Constraints:
//
// - 1 <= strs.length <= 200
// - 0 <= strs[i].length <= 200
// - strs[i] consists of only lowercase English letters if it is non-empty.
package longestcommonprefix

func longestCommonPrefix(strs []string) string {
	// Approach: Shrink the first string's prefix against each other string, cutting it at the first mismatch or shorter length.
	prefix := []byte(strs[0])
	maxLen := len(prefix)

	for _, s := range strs[1:] {
		if len(s) < maxLen {
			maxLen = len(s)
		}

		for i, b := range []byte(s)[:maxLen] {
			if b != prefix[i] {
				prefix = prefix[:i]
				maxLen = i
				break
			}
		}
	}

	return string(prefix[:maxLen])
}
