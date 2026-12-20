// Package minimumdeletionstomakestringbalanced is LeetCode problem 1653, Minimum Deletions to Make String Balanced.
//
// Return the minimum number of deletions to make a string of 'a's and 'b's have no 'b' before an 'a'.
//
// https://leetcode.com/problems/minimum-deletions-to-make-string-balanced/
//
// You are given a string s consisting only of characters 'a' and 'b'.
//
// You can delete any number of characters in s to make s balanced. s is balanced if there is no pair of indices (i,j) such that i < j and s[i] = 'b' and s[j]= 'a'.
//
// Return the minimum number of deletions needed to make s balanced.
//
// Constraints:
//
// - 1 <= s.length <= 10^5
// - s[i] is 'a' or 'b'.
package minimumdeletionstomakestringbalanced

func minimumDeletions(s string) int {
	// Approach: Count b's seen so far and, for each 'a', keep the cheaper of deleting it or deleting all earlier b's.
	// Keep track of the best result and how many b's we encounter
	var res, countB int
	for _, r := range s {
		if r == 'b' {
			countB++
			continue
		}

		// For each 'a', choose to delete this 'a' (res+1) or all previous 'b's (countB)
		res++
		if res > countB {
			res = countB
		}
	}

	return res
}
