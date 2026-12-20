// Package longestvalidparentheses is LeetCode problem 32, Longest Valid Parentheses.
//
// Return the length of the longest valid parentheses substring.
//
// https://leetcode.com/problems/longest-valid-parentheses/
//
// Given a string containing just the characters '(' and ')', return the length of the longest valid (well-formed) parentheses substring.
//
// Constraints:
//
// - 0 <= s.length <= 3 * 10^4
// - s[i] is '(', or ')'.
package longestvalidparentheses

func longestValidParentheses(s string) int {
	// Approach: Match each ')' with its nearest unmatched '(' and mark both valid, then return the longest run of valid positions.
	// Record which parentheses are valid
	valid := make([]bool, len(s))

	// Keep track of how many parentheses were opened
	var opened int

	for i, r := range s {
		if r == '(' {
			// Record the fact that a parenthesis was opened
			opened++
		} else if opened > 0 {
			// Close the parenthesis
			opened--

			// Mark the closure as valid since we have a corresponding open
			valid[i] = true

			// Decrease the index, skipping over already validated parentheses
			// Note that out of bounds is impossible since we know
			// a corresponding open exists and is not marked valid yet.
			for i--; valid[i]; i-- {
			}

			// Mark the corresponding open as valid
			valid[i] = true
		}
	}

	// Count the longest consecutive true values
	var cur, longest int
	for _, v := range valid {
		if v {
			cur++
		} else {
			longest = max(longest, cur)
			cur = 0
		}
	}

	return max(longest, cur)
}
