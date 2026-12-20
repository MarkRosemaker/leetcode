// Package getequalsubstringswithinbudget is LeetCode problem 1208, Get Equal Substrings Within Budget.
//
// Return the length of the longest substring of s that can be changed to match t within a budget.
//
// https://leetcode.com/problems/get-equal-substrings-within-budget/
//
// You are given two strings s and t of the same length and an integer maxCost.
//
// You want to change s to t. Changing the i^th character of s to i^th character of t costs |s[i] - t[i]| (i.e., the absolute difference between the ASCII values of the characters).
//
// Return the maximum length of a substring of s that can be changed to be the same as the corresponding substring of t with a cost less than or equal to maxCost. If there is no substring from s that can be changed to its corresponding substring from t, return 0.
//
// Constraints:
//
// - 1 <= s.length <= 10^5
// - t.length == s.length
// - 0 <= maxCost <= 10^6
// - s and t consist of only lowercase English letters.
package getequalsubstringswithinbudget

func equalSubstring(s, t string, maxCost int) int {
	// Approach: Use a sliding window over per-character change costs, shrinking from the left while the window's total cost exceeds the budget.
	n := len(s)

	// Calculate the costs for changing each character
	costs := make([]int, n)
	for i := range n {
		costs[i] = absoluteDiff(s[i], t[i])
	}

	sumCost := 0

	res := 0
	l := 0
	for r, cost := range costs {
		sumCost += cost

		// Shift left side of the window to the right until cost is within budget
		for sumCost > maxCost {
			sumCost -= costs[l]
			l++
		}

		// Update the result
		res = max(res, r-l+1)
	}

	return res
}

func absoluteDiff(a, b byte) int {
	if a < b {
		return int(b - a)
	}

	return int(a - b)
}
