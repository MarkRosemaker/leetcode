// Package countandsay is LeetCode problem 38, Count and Say.
//
// Return the nth term of the count-and-say sequence.
//
// https://leetcode.com/problems/count-and-say/
//
// The count-and-say sequence is a sequence of digit strings defined by the recursive formula:
//
// - countAndSay(1) = "1"
// - countAndSay(n) is the run-length encoding of countAndSay(n - 1).
//
// Run-length encoding (http://en.wikipedia.org/wiki/Run-length_encoding) (RLE) is a string compression method that works by replacing each maximal group of consecutive identical characters with the concatenation of the length of the group followed by the character itself. For example, to compress the string "3322251" we replace "33" with "23", replace "222" with "32", replace "5" with "15", and replace "1" with "11". Thus the compressed string becomes "23321511".
//
// Given a positive integer n, return the n^th element of the count-and-say sequence.
//
// Constraints:
//
// - 1 <= n <= 30
//
// Follow up: Could you solve it iteratively?
package countandsay

import (
	"strings"
)

func countAndSay(n int) string {
	// Approach: Build each term from run-length groups of the previous one, merging adjacent groups that repeat a digit, then expand to a string.
	return toString(countAndSayEncoded(n))
}

// Digit represents a group in the count-and-say sequence: [count, digit value].
type Digit [2]int

const count, value = 0, 1

// countAndSayEncoded generates the count-and-say sequence up to the nth term,
// returning it as a slice of Digit structs, where each Digit is [count, value].
func countAndSayEncoded(n int) []Digit {
	res := []Digit{{1, 1}} // Start with the first term: "1"

	// add appends a new Digit or increments the count if the digit matches the last one.
	add := func(digit Digit) {
		if len(res) > 0 && res[len(res)-1][value] == digit[value] {
			res[len(res)-1][count] += digit[count] // Increment count if same digit
			return
		}

		res = append(res, digit) // Add new digit group
	}

	// Build the sequence up to the nth term
	for range n - 1 {
		prev := res
		res = []Digit{}

		// For each group in the previous term, "say" its count and value
		for _, digit := range prev {
			add(Digit{1, digit[count]}) // Say the count
			add(Digit{1, digit[value]}) // Say the value
		}
	}

	return res
}

func toString(digits []Digit) string {
	res := strings.Builder{}
	for _, digit := range digits {
		count, val := digit[0], digit[1]
		res.Grow(count) // Increase capacity for performance

		b := byte('0' + val)
		for range count {
			res.WriteByte(b)
		}
	}

	return res.String()
}
