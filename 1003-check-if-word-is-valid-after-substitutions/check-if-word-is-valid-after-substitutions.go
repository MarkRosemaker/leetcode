// Package checkifwordisvalidaftersubstitutions is LeetCode problem 1003, Check If Word Is Valid After Substitutions.
//
// Determine if a string can be built by repeatedly inserting "abc" into an empty string.
//
// https://leetcode.com/problems/check-if-word-is-valid-after-substitutions/
//
// Given a string s, determine if it is valid.
//
// A string s is valid if, starting with an empty string t = "", you can transform t into s after performing the following operation any number of times:
//
// - Insert string "abc" into any position in t. More formally, t becomes t_left + "abc" + t_right, where t == t_left + t_right. Note that t_left and t_right may be empty.
//
// Return true if s is a valid string, otherwise, return false.
//
// Constraints:
//
// - 1 <= s.length <= 2 * 10^4
// - s consists of letters 'a', 'b', and 'c'
package checkifwordisvalidaftersubstitutions

func isValid(s string) bool {
	// Approach: Use a stack where 'a' pushes, 'b' turns a top 'a' into 'b', and 'c' pops a top 'b', accepting only if the stack ends empty.
	var parsed []byte

	for _, b := range []byte(s) {
		switch b {
		case 'a':
			parsed = append(parsed, 'a') // start parsing a new "abc" string
		case 'b':
			l := len(parsed)
			if l == 0 || parsed[l-1] != 'a' {
				return false
			}

			parsed[l-1] = 'b' // parsing continued from 'a' to 'b'
		case 'c':
			l := len(parsed)
			if l == 0 || parsed[l-1] != 'b' {
				return false
			}

			parsed = parsed[:l-1] // we finished parsing an "abc" string
		}
	}

	return len(parsed) == 0 // check if some a's or b's too many
}
