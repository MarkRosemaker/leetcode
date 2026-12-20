// Package shiftingletters is LeetCode problem 848, Shifting Letters.
//
// Shift the first i + 1 letters of a string shifts[i] times for every i and return the result.
//
// https://leetcode.com/problems/shifting-letters/
//
// You are given a string s of lowercase English letters and an integer array shifts of the same length.
//
// Call the shift() of a letter, the next letter in the alphabet, (wrapping around so that 'z' becomes 'a').
//
// - For example, shift('a') = 'b', shift('t') = 'u', and shift('z') = 'a'.
//
// Now for each shifts[i] = x, we want to shift the first i + 1 letters of s, x times.
//
// Return the final string after all such shifts to s are applied.
//
// Constraints:
//
// - 1 <= s.length <= 10^5
// - s consists of lowercase English letters.
// - shifts.length == s.length
// - 0 <= shifts[i] <= 10^9
package shiftingletters

import "slices"

const numLetters = 'z' - 'a' + 1

func shiftingLetters(s string, shifts []int) string {
	// Approach: Walk the shifts backwards, accumulating a suffix sum that shifts each letter modulo 26.
	res := []byte(s)
	offset := 0

	for i, x := range slices.Backward(shifts) {
		offset += x
		res[i] = byte((int(res[i]-'a')+offset)%numLetters) + 'a'
	}

	return string(res)
}
