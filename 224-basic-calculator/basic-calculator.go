// Package basiccalculator is LeetCode problem 224, Basic Calculator.
//
// Evaluate an expression with +, -, parentheses and spaces without eval.
//
// https://leetcode.com/problems/basic-calculator/
//
// Given a string s representing a valid expression, implement a basic calculator to evaluate it, and return the result of the evaluation.
//
// Note: You are not allowed to use any built-in function which evaluates strings as mathematical expressions, such as eval().
//
// Constraints:
//
// - 1 <= s.length <= 3 * 10^5
// - s consists of digits, '+', '-', '(', ')', and ' '.
// - s represents a valid expression.
// - '+' is not used as a unary operation (i.e., "+1" and "+(2 + 3)" is invalid).
// - '-' could be used as a unary operation (i.e., "-1" and "-(2 + 3)" is valid).
// - There will be no two consecutive operators in the input.
// - Every number and running calculation will fit in a signed 32-bit integer.
package basiccalculator

func calculate(s string) int {
	// Approach: Scan once with a running sum and sign, pushing the sum and the preceding sign onto stacks at each parenthesis.
	// The result and the current number being parsed
	var res, currNum int

	subtractNext := false

	// Stack to store results before entering parentheses
	results := []int{}
	// Stack tracking whether a minus sign precedes each parenthesis
	minuses := []bool{}

	// Add the current number to the result and reset it
	finishCurrNum := func() {
		if subtractNext {
			res -= currNum
		} else {
			res += currNum
		}

		currNum = 0
	}

	for _, r := range s {
		switch r {
		default: // r is between '0' and '9', parse the number
			currNum *= 10
			currNum += int(r - '0')
		case '+', '-':
			finishCurrNum()

			subtractNext = r == '-'
		case '(':
			results = append(results, res)
			minuses = append(minuses, subtractNext)
			res = 0
			subtractNext = false
		case ')':
			finishCurrNum()

			if pop(&minuses) {
				res *= -1
			}

			res += pop(&results)
		case ' ': // ignore
		}
	}

	finishCurrNum()

	return res
}

// pop removes and returns the last element from the given slice pointer.
// It panics if the slice is empty.
func pop[T any](arr *[]T) T {
	idxLast := len(*arr) - 1
	res := (*arr)[idxLast]
	*arr = (*arr)[:idxLast]
	return res
}
