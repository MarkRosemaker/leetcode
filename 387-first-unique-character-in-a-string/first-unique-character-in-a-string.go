// Package firstuniquecharacterinastring is LeetCode problem 387, First Unique Character in a String.
//
// Return the index of the first non-repeating character in a string, or -1.
//
// https://leetcode.com/problems/first-unique-character-in-a-string/
//
// Given a string s, find the first non-repeating character in it and return its index. If it does not exist, return -1.
//
// Constraints:
//
// - 1 <= s.length <= 10^5
// - s consists of only lowercase English letters.
package firstuniquecharacterinastring

const numLetters = 'z' - 'a' + 1

func firstUniqChar(s string) int {
	// Approach: Count each letter's frequency, then return the index of the first letter that occurs once.
	// Count the frequency of characters
	charFreq := [numLetters]int{}
	for _, r := range s {
		charFreq[r-'a']++
	}

	// Return the first character with frequency of 1
	for i, r := range s {
		if charFreq[r-'a'] == 1 {
			return i
		}
	}

	return -1
}
