// Package longestsubstringwithoutrepeatingcharacters is LeetCode problem 3, Longest Substring Without Repeating Characters.
//
// Find the length of the longest substring in s without duplicate characters.
//
// https://leetcode.com/problems/longest-substring-without-repeating-characters/
//
// Given a string s, find the length of the longest substring without duplicate characters.
//
// Constraints:
//
// - 0 <= s.length <= 10^5
// - s consists of English letters, digits, symbols and spaces.
package longestsubstringwithoutrepeatingcharacters

func lengthOfLongestSubstring(s string) int {
	// Approach: Sliding window with hash map. Track characters and their indices. Move window to avoid duplicates.
	// map characters to their last seen index
	chars := map[rune]int{}

	// a left pointer
	l := -1

	res := 0
	for i, r := range s {
		if lastIdx, ok := chars[r]; ok && l < lastIdx {
			l = lastIdx // update the pointer: r was already present at lastIdx
		}

		chars[r] = i // record the last index encountered

		if length := i - l; length > res {
			res = length
		}
	}

	return res
}
