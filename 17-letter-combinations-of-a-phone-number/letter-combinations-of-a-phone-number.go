// Package lettercombinationsofaphonenumber is LeetCode problem 17, Letter Combinations of a Phone Number.
//
// Return all letter combinations a string of phone keypad digits could represent.
//
// https://leetcode.com/problems/letter-combinations-of-a-phone-number/
//
// Given a string containing digits from 2-9 inclusive, return all possible letter combinations that the number could represent. Return the answer in any order.
//
// A mapping of digits to letters (just like on the telephone buttons) is given below. Note that 1 does not map to any letters.
//
// 1200px-telephone-keypad2svg.png
//
// Constraints:
//
// - 1 <= digits.length <= 4
// - digits[i] is a digit in the range ['2', '9'].
package lettercombinationsofaphonenumber

// the letters for each number.
var letters = map[byte][]byte{
	'2': {'a', 'b', 'c'},
	'3': {'d', 'e', 'f'},
	'4': {'g', 'h', 'i'},
	'5': {'j', 'k', 'l'},
	'6': {'m', 'n', 'o'},
	'7': {'p', 'q', 'r', 's'},
	'8': {'t', 'u', 'v'},
	'9': {'w', 'x', 'y', 'z'},
}

func letterCombinations(digits string) []string {
	// Approach: Backtrack over the digits, appending each mapped letter and recording the combination once every digit is used.
	// special case
	if digits == "" {
		return nil
	}

	var (
		res       []string
		backtrack func(idx int, combo []byte)
	)

	backtrack = func(idx int, combo []byte) {
		if idx == len(digits) {
			// we are done, append the result
			res = append(res, string(combo))
			return
		}

		// continue creating results for each letter
		for _, letter := range letters[digits[idx]] {
			backtrack(idx+1, append(combo, letter))
		}
	}

	backtrack(0, nil)

	return res
}
