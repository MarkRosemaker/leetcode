// Package validanagram is LeetCode problem 242, Valid Anagram.
//
// Return true if t is an anagram of s, and false otherwise.
//
// https://leetcode.com/problems/valid-anagram/
//
// Given two strings s and t, return true if t is an anagram of s, and false otherwise.
//
// Constraints:
//
// - 1 <= s.length, t.length <= 5 * 10^4
// - s and t consist of lowercase English letters.
//
// Follow up: What if the inputs contain Unicode characters? How would you adapt your solution to such a case?
package validanagram

const numLetters int = 'z' - 'a' + 1

func isAnagram(s, t string) bool {
	// Approach: Use a fixed-size array to count letter frequencies, and compare the counts for both strings.
	// early exit if the lengths are different
	if len(s) != len(t) {
		return false
	}

	// create a "map" of the letters mapped to their count
	letters := [numLetters]int{}
	for _, b := range []byte(s) {
		letters[b-'a']++
	}

	for _, b := range []byte(t) {
		if letters[b-'a'] == 0 {
			return false // t has a non-matching letter
		}

		letters[b-'a']--
	}

	return true
}
