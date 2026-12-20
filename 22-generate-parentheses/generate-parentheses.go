// Package generateparentheses is LeetCode problem 22, Generate Parentheses.
//
// Generate all combinations of n pairs of well-formed parentheses.
//
// https://leetcode.com/problems/generate-parentheses/
//
// Given n pairs of parentheses, write a function to generate all combinations of well-formed parentheses.
//
// Constraints:
//
// - 1 <= n <= 8
package generateparentheses

func generateParenthesis(n int) []string {
	// Approach: Backtrack position by position, adding an open bracket while any remain and a close bracket while one is unmatched.
	var (
		res       []string
		len       = n * 2
		combo     = make([]byte, len)
		backtrack func(pos, open, remaining int)
	)

	backtrack = func(pos, open, remaining int) {
		// we are done, append the current combination
		if pos == len {
			res = append(res, string(combo))
			return
		}

		// scenario: we open another bracket
		if remaining > 0 {
			combo[pos] = '('
			backtrack(pos+1, open+1, remaining-1)
		}

		// scenario: we close a bracket
		if open > 0 {
			combo[pos] = ')'
			backtrack(pos+1, open-1, remaining)
		}
	}

	backtrack(0, 0, n)

	return res
}
