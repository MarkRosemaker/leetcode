// Package palindromicsubstrings is LeetCode problem 647, Palindromic Substrings.
//
// Return the number of palindromic substrings in a string.
//
// https://leetcode.com/problems/palindromic-substrings/
//
// Given a string s, return the number of palindromic substrings in it.
//
// A string is a palindrome when it reads the same backward as forward.
//
// A substring is a contiguous sequence of characters within the string.
//
// Constraints:
//
// - 1 <= s.length <= 1000
// - s consists of lowercase English letters.
package palindromicsubstrings

func countSubstrings(s string) int {
	// Approach: Expand around each character and pair of characters as the center.
	count := len(s) // all the characters themselves

	countPalindromesWithCenter := func(l, r int) {
		for 0 <= l && r < len(s) && s[l] == s[r] {
			count++
			l--
			r++
		}
	}

	for center := range len(s) {
		// count the palindromes of odd length with the given center
		countPalindromesWithCenter(center-1, center+1)
		// count the palindromes of even length with the given center
		countPalindromesWithCenter(center, center+1)
	}

	return count
}
