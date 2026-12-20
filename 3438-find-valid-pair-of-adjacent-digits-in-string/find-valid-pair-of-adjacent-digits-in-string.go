// Package findvalidpairofadjacentdigitsinstring is LeetCode problem 3438, Find Valid Pair of Adjacent Digits in String.
//
// Return the first pair of adjacent distinct digits that each appear as many times as their value, or "".
//
// https://leetcode.com/problems/find-valid-pair-of-adjacent-digits-in-string/
//
// You are given a string s consisting only of digits. A valid pair is defined as two adjacent digits in s such that:
//
// - The first digit is not equal to the second.
// - Each digit in the pair appears in s exactly as many times as its numeric value.
//
// Return the first valid pair found in the string s when traversing from left to right. If no valid pair exists, return an empty string.
//
// Constraints:
//
// - 2 <= s.length <= 100
// - s only consists of digits from '1' to '9'.
package findvalidpairofadjacentdigitsinstring

func findValidPair(s string) string {
	// Approach: Count each digit, then scan adjacent distinct digits whose counts equal their values and return the first such pair.
	count := map[byte]int{}
	for _, b := range []byte(s) {
		count[b]++
	}

	var prev byte
	for _, b := range []byte(s) {
		if prev == b {
			continue
		}

		if count[b] != int(b-'0') {
			prev = 0 // invalidate prev
			continue
		}

		if prev > 0 {
			return string([]byte{prev, b})
		}

		prev = b
	}

	return ""
}
