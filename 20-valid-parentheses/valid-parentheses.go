// Package validparentheses is LeetCode problem 20, Valid Parentheses.
//
// Determine if s containing '()', '[]', '{}' is valid.
//
// https://leetcode.com/problems/valid-parentheses/
//
// Given a string s containing just the characters '(', ')', '{', '}', '[' and ']', determine if the input string is valid.
//
// An input string is valid if:
//
// 1. Open brackets must be closed by the same type of brackets.
// 2. Open brackets must be closed in the correct order.
// 3. Every close bracket has a corresponding open bracket of the same type.
//
// Constraints:
//
// - 1 <= s.length <= 10^4
// - s consists of parentheses only '()[]{}'.
package validparentheses

func isValid(s string) bool {
	// Approach: Use a stack. Push open brackets, pop and check for matching close brackets.
	if len(s)%2 != 0 {
		return false // only consists of paranthesis, validity not possible if odd numbered
	}

	// record what brackets were opened
	opened := make([]byte, len(s)/2)
	openedIdx := 0

	// loop throuth the string
	charsLeft := len(s)
	for _, b := range []byte(s) {
		charsLeft--

		switch b {
		case '(', '[', '{':
			if charsLeft <= openedIdx {
				return false // too many brackets open, not possible to close them all
			}

			opened[openedIdx] = b
			openedIdx++
		case ')', ']', '}':
			if openedIdx == 0 || closingMismatch(opened[openedIdx-1], b) {
				return false
			}

			openedIdx--
		}
	}

	return openedIdx == 0
}

func closingMismatch(opening, closing byte) bool {
	switch closing {
	case ')':
		return opening != '('
	default:
		return closing-opening != 2
	}
}
