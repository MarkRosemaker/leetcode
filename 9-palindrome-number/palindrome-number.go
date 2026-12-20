// Package palindromenumber is LeetCode problem 9, Palindrome Number.
//
// Determine if an integer reads the same backward as forward.
//
// https://leetcode.com/problems/palindrome-number/
//
// Given an integer x, return true if x is a palindrome, and false otherwise.
//
// Constraints:
//
// - -2^31 <= x <= 2^31 - 1
//
// Follow up: Could you solve it without converting the integer to a string?
package palindromenumber

func isPalindrome(x int) bool {
	// Approach: Reverse the lower half of the digits and compare it with the remaining upper half, rejecting negatives and trailing zeros.
	if x == 0 {
		return true // 0 is a palindrome
	}

	// Negative numbers and numbers ending with 0 (but not 0 itself) can't be palindromes
	if x < 0 || x%10 == 0 {
		return false
	}

	// Build the reverse of the number
	reverse := 0
	for x > reverse {
		// Append the last digit to the reverse
		reverse *= 10
		reverse += x % 10
		x /= 10
	}

	// For even length, x == reverse; for odd length, x == reverse/10
	return x == reverse || x == reverse/10
}
