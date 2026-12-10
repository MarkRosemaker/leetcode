// Package validpalindrome is LeetCode problem 125, Valid Palindrome.
//
// Return true if a given string is a palindrome, after converting all uppercase letters into lowercase letters and removing all non-alphanumeric characters.
//
// https://leetcode.com/problems/valid-palindrome/
//
// A phrase is a palindrome if, after converting all uppercase letters into lowercase letters and removing all non-alphanumeric characters, it reads the same forward and backward. Alphanumeric characters include letters and numbers.
//
// Given a string s, return true if it is a palindrome, or false otherwise.
//
// Constraints:
//
// - 1 <= s.length <= 2 * 10^5
// - s consists only of printable ASCII characters.
package validpalindrome

func isPalindrome(s string) bool {
	// Approach: Use two pointers to compare characters from the start and end, skipping non-alphanumeric characters.
	for i, j := 0, len(s)-1; i < j; {
		// skip non-alphanumeric characters
		if !isAlphaNum(s[i]) {
			i++
			continue
		}

		if !isAlphaNum(s[j]) {
			j--
			continue
		}

		// convert uppercase to lowercase and compare
		if toLower(s[i]) != toLower(s[j]) {
			return false
		}

		// move to the next characters
		i++
		j--
	}

	return true
}

func isAlphaNum(b byte) bool {
	return 'a' <= b && b <= 'z' ||
		'A' <= b && b <= 'Z' ||
		'0' <= b && b <= '9'
}

func toLower(b byte) byte {
	const diff = 'a' - 'A'
	if 'A' <= b && b <= 'Z' {
		return b + diff
	}

	return b
}
