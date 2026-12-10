// Package longestpalindromicsubstring is LeetCode problem 5, Longest Palindromic Substring.
//
// Find the longest palindromic substring in s.
//
// https://leetcode.com/problems/longest-palindromic-substring/
//
// Given a string s, return the longest palindromic substring in s.
//
// Constraints:
//
// - 1 <= s.length <= 1000
// - s consist of only digits and English letters.
package longestpalindromicsubstring

func longestPalindrome(s string) string {
	// Approach: Expand around center. Check odd and even length palindromes.
	n := len(s)

	expandAroundCentre := func(l, r int) (int, int) {
		for 0 <= l && r < n && s[l] == s[r] {
			l--
			r++
		}

		return l + 1, r
	}

	resL, resR := 0, 0

	// O(nm) - with n the length of the string, m the length of the palindrome
	// loop over a position in the string which is the center of a palindrome
	for center := range len(s) {
		// find the odd palindrome
		// and check if it is longer than the result we have
		if l, r := expandAroundCentre(center-1, center+1); resR-resL < r-l {
			resL, resR = l, r
		}

		// find the even palindrome
		// and check if it is longer than the result we have
		if l, r := expandAroundCentre(center, center+1); resR-resL < r-l {
			resL, resR = l, r
		}
	}

	return s[resL:resR]
}

func longestPalindrome2(s string) string {
	resL, resR := 0, 0

	// O(n^2) - check all substrings but skip the ones that wouldn't be long enough
	for l := range len(s) {
	SUBSTRINGS:
		// check on all substrings after l
		// by starting with the longest, we can save time if we find a very long one
		// i.e. l+resR-resL might get larger, saving us loops
		for r := len(s); resR-resL < r-l; r-- {
			// Note: if r <= l + resR - resL,
			// the result would the same length or shorter than the result we already have

			// check if the substring is a palindrome
			for lCheck, rCheck := l, r-1; lCheck < rCheck; {
				if s[lCheck] != s[rCheck] {
					continue SUBSTRINGS // not a palindrome
				}

				lCheck++
				rCheck--
			}

			// update the result
			resL, resR = l, r
		}
	}

	return s[resL:resR]
}
