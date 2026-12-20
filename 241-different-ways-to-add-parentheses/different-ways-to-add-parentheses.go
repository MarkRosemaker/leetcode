// Package differentwaystoaddparentheses is LeetCode problem 241, Different Ways to Add Parentheses.
//
// Return all results of computing an expression with every possible grouping of parentheses.
//
// https://leetcode.com/problems/different-ways-to-add-parentheses/
//
// Given a string expression of numbers and operators, return all possible results from computing all the different possible ways to group numbers and operators. You may return the answer in any order.
//
// The test cases are generated such that the output values fit in a 32-bit integer and the number of different results does not exceed 10^4.
//
// Constraints:
//
// - 1 <= expression.length <= 20
// - expression consists of digits and the operator '+', '-', and '*'.
// - All the integer values in the input expression are in the range [0, 99].
// - The integer values in the input expression do not have a leading '-' or '+' denoting the sign.
package differentwaystoaddparentheses

func diffWaysToCompute(expression string) []int {
	// Approach: Parse numbers and operators, then recursively split at every operator and combine every result of the left and right sides.
	// Parse the expression into numbers and operators.
	// For example, "2*3-4*5" becomes nums = [2, 3, 4, 5] and ops = ['*', '-', '*'].
	var (
		// Current number being parsed.
		num int
		// Parsed numbers.
		nums []int
		// Parsed operators.
		ops []rune
	)

	for _, r := range expression {
		switch r {
		case '+', '-', '*':
			// Finish parsing the current number.
			nums = append(nums, num)
			num = 0

			// Append the operator to the list of operators.
			ops = append(ops, r)
		default:
			// Parse the digit and update the current number.
			num *= 10
			num += int(r - '0')
		}
	}

	// Append the last number to the list of numbers.
	nums = append(nums, num)

	// Evaluate the expression with the parsed numbers and operators.
	return eval(nums, ops)
}

func eval(nums []int, ops []rune) []int {
	// If there are no operators, return the numbers as the result.
	if len(ops) == 0 {
		return nums
	}

	var res []int
	for i, op := range ops {
		// Evaluate the left and right parts of the expression.
		left, right := eval(nums[:i+1], ops[:i]), eval(nums[i+1:], ops[i+1:])

		// Combine the results based on the operator.
		for _, l := range left {
			for _, r := range right {
				switch op {
				case '-':
					res = append(res, l-r)
				case '*':
					res = append(res, l*r)
				case '+':
					res = append(res, l+r)
				}
			}
		}
	}

	return res
}
