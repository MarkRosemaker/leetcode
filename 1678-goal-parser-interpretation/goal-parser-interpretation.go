// Package goalparserinterpretation is LeetCode problem 1678, Goal Parser Interpretation.
//
// Interpret a command of "G", "()" and "(al)" as the Goal Parser does.
//
// https://leetcode.com/problems/goal-parser-interpretation/
//
// You own a Goal Parser that can interpret a string command. The command consists of an alphabet of "G", "()" and/or "(al)" in some order. The Goal Parser will interpret "G" as the string "G", "()" as the string "o", and "(al)" as the string "al". The interpreted strings are then concatenated in the original order.
//
// Given the string command, return the Goal Parser's interpretation of command.
//
// Constraints:
//
// - 1 <= command.length <= 100
// - command consists of "G", "()", and/or "(al)" in some order.
package goalparserinterpretation

func interpret(command string) string {
	// Approach: Scan the command, emitting 'G' for G, 'o' for "()" and "al" for "(al)".
	n := len(command)
	res := make([]byte, 0, n)

	for i := 0; i < n; i++ {
		switch command[i] {
		case 'G':
			res = append(res, 'G')
		case '(':
			i++
			// Check if the next characters form "()"; otherwise, handle "(al)"
			if command[i] == ')' {
				res = append(res, 'o')
			} else { // if i+2 < n && command[i] == 'a' && command[i+1] == 'l' && command[i+2] == ')'
				res = append(res, 'a', 'l')
				i += 2 // Skip 'l' and ')'
			}
		}
	}

	return string(res)
}
