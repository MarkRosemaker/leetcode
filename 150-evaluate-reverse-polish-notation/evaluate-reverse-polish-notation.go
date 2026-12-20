// Package evaluatereversepolishnotation is LeetCode problem 150, Evaluate Reverse Polish Notation.
//
// Evaluate an arithmetic expression in Reverse Polish Notation.
//
// https://leetcode.com/problems/evaluate-reverse-polish-notation/
//
// You are given an array of strings tokens that represents an arithmetic expression in a Reverse Polish Notation (http://en.wikipedia.org/wiki/Reverse_Polish_notation).
//
// Evaluate the expression. Return an integer that represents the value of the expression.
//
// Note that:
//
// - The valid operators are '+', '-', '*', and '/'.
// - Each operand may be an integer or another expression.
// - The division between two integers always truncates toward zero.
// - There will not be any division by zero.
// - The input represents a valid arithmetic expression in a reverse polish notation.
// - The answer and all the intermediate calculations can be represented in a 32-bit integer.
//
// Constraints:
//
// - 1 <= tokens.length <= 10^4
// - tokens[i] is either an operator: "+", "-", "*", or "/", or an integer in the range [-200, 200].
package evaluatereversepolishnotation

import (
	"strconv"
)

func evalRPN(tokens []string) int {
	// Approach: Use a stack, pushing numbers and replacing the top two with their result on each operator.
	args := []int{}

	for _, t := range tokens {
		switch t {
		case "+":
			args[len(args)-2] += args[len(args)-1]
			args = args[:len(args)-1]
		case "*":
			args[len(args)-2] *= args[len(args)-1]
			args = args[:len(args)-1]
		case "/":
			args[len(args)-2] /= args[len(args)-1]
			args = args[:len(args)-1]
		case "-":
			args[len(args)-2] -= args[len(args)-1]
			args = args[:len(args)-1]
		default:
			num, _ := strconv.Atoi(t)
			args = append(args, num)
		}
	}

	return args[0]
}
