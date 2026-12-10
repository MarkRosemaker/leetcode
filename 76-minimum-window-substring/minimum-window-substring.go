// Package minimumwindowsubstring is LeetCode problem 76, Minimum Window Substring.
//
// Return the minimum window substring of s that contains all characters of t.
//
// https://leetcode.com/problems/minimum-window-substring/
//
// Given two strings s and t of lengths m and n respectively, return the minimum window substring of s such that every character in t (including duplicates) is included in the window. If there is no such substring, return the empty string "".
//
// The testcases will be generated such that the answer is unique.
//
// Constraints:
//
// - m == s.length
// - n == t.length
// - 1 <= m, n <= 10^5
// - s and t consist of uppercase and lowercase English letters.
//
// Follow up: Could you find an algorithm that runs in O(m + n) time?
package minimumwindowsubstring

import "math"

const dictLen = 'z' - 'A' + 1

func minWindow(s, t string) string {
	// Approach: Use a sliding window to track the needed characters and adjust the window to find the minimum substring.
	// create a dictionary of all letters we need
	needed := [dictLen]int{}

	// record that the characters in t are needed
	for _, b := range []byte(t) {
		needed[b-'A']++
	}

	// set need count of all other characters to minimal value
	// count how many unique characters we need
	numUniqNeeded := 0
	for i, count := range needed {
		if count == 0 {
			needed[i] = math.MinInt
		} else {
			numUniqNeeded++
		}
	}

	l := 0
	res, resLen := "", math.MaxInt // initialize result
	for r, b := range []byte(s) {
		// evaluate the new character on the right
		if count := needed[b-'A']; count != math.MaxInt {
			needed[b-'A']-- // we need one less of this character

			// check if this was the last of this character type we needed
			if count == 1 { // i.e. count--; count == 0
				numUniqNeeded--
			}
		}

		// if we still need characters, continue expanding the window to the right
		if numUniqNeeded > 0 {
			continue
		}

		// we have all the character we need, try to decrease the window
		for l <= r {
			// check if we found a better result
			if len := r - l + 1; len < resLen {
				res = s[l : r+1]
				resLen = len
			}

			// check on the left most character
			switch needed[s[l]-'A'] {
			case math.MinInt: // do nothing, letter does not matter
			case 0:
				// we need an additional character after moving the window
				numUniqNeeded++
				fallthrough
			default:
				needed[s[l]-'A']++ // mark the letter as needed
			}

			l++ // shrink the left side

			if numUniqNeeded > 0 {
				break // should not shrink more, no longer satisfies condition
			}
		}
	}

	return res
}
