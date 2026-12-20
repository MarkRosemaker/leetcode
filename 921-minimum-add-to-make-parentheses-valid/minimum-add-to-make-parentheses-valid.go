// Package minimumaddtomakeparenthesesvalid is LeetCode problem 921, Minimum Add to Make Parentheses Valid.
//
// Return the minimum number of parentheses to add to make a parentheses string valid.
//
// https://leetcode.com/problems/minimum-add-to-make-parentheses-valid/
//
// A parentheses string is valid if and only if:
//
// - It is the empty string,
// - It can be written as AB (A concatenated with B), where A and B are valid strings, or
// - It can be written as (A), where A is a valid string.
//
// You are given a parentheses string s. In one move, you can insert a parenthesis at any position of the string.
//
// - For example, if s = "()))", you can insert an opening parenthesis to be "(**(**)))" or a closing parenthesis to be "())**)**)".
//
// Return the minimum number of moves required to make s valid.
//
// Constraints:
//
// - 1 <= s.length <= 1000
// - s[i] is either '(' or ')'.
package minimumaddtomakeparenthesesvalid

func minAddToMakeValid(s string) int {
	// Approach: Count open parentheses still unmatched, adding one for each close parenthesis with nothing to match, and return the sum.
	numOpened := 0
	added := 0

	for _, r := range s {
		switch {
		case r == '(':
			numOpened++
		case numOpened > 0:
			numOpened--
		default:
			added++
		}
	}

	return added + numOpened
}
