// Package reconstructoriginaldigitsfromenglish is LeetCode problem 423, Reconstruct Original Digits from English.
//
// Return the digits, in ascending order, whose English names are scrambled together in a string.
//
// https://leetcode.com/problems/reconstruct-original-digits-from-english/
//
// Given a string s containing an out-of-order English representation of digits 0-9, return the digits in ascending order.
//
// Constraints:
//
// - 1 <= s.length <= 10^5
// - s[i] is one of the characters ["e","g","f","i","h","o","n","s","r","u","t","w","v","x","z"].
// - s is guaranteed to be valid.
package reconstructoriginaldigitsfromenglish

var digits = []struct {
	num     uint8
	english []byte
	uniq    byte
}{
	{0, []byte("zero"), 'z'},  // only one with z
	{2, []byte("two"), 'w'},   // only one with w
	{4, []byte("four"), 'u'},  // only one with u
	{1, []byte("one"), 'o'},   // only one with o except two and four
	{6, []byte("six"), 'x'},   // only one with x
	{8, []byte("eight"), 'g'}, // only one with g
	{3, []byte("three"), 'r'}, // only one with r except above
	{5, []byte("five"), 'f'},  // only one with f except above
	{7, []byte("seven"), 'v'}, // only one with v except 5
	{9, []byte("nine"), 'n'},  // rest
}

const numChars = 'z' - 'a' + 1

func originalDigits(s string) string {
	// Approach: Count letters, then peel off digits in an order where each has a letter unique among those left, and emit the digits ascending.
	// Count bytes
	charFreq := [numChars]int{}
	for _, ch := range s {
		charFreq[ch-'a']++
	}

	numDigits := 0
	digitFreq := make([]int, 10)

	for _, digit := range digits {
		for charFreq[digit.uniq-'a'] > 0 {
			for _, b := range digit.english {
				charFreq[b-'a']--
			}

			digitFreq[digit.num]++
			numDigits++
		}
	}

	i := 0
	res := make([]byte, numDigits)
	for digit, count := range digitFreq {
		b := byte(digit) + '0'
		for range count {
			res[i] = b
			i++
		}
	}

	return string(res)
}
