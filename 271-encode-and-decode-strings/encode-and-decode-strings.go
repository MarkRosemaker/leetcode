// Package encodeanddecodestrings is LeetCode problem 271, Encode and Decode Strings.
//
// Design an algorithm to encode a list of strings to a string and decode it back.
//
// https://leetcode.com/problems/encode-and-decode-strings/
//
// Design an algorithm to encode a list of strings to a string. The encoded string is then sent over the network and is decoded back to the original list of strings.
//
// Machine 1 (sender) has the function:
//
//	string encode(vector<string> strs) {
//	  // ... your code
//	  return encoded_string;
//	}
//
// Machine 2 (receiver) has the function:
//
//	vector<string> decode(string s) {
//	  //... your code
//	  return strs;
//	}
//
// So Machine 1 does:
//
//	string encoded_string = encode(strs);
//
// and Machine 2 does:
//
//	vector<string> strs2 = decode(encoded_string);
//
// strs2 in Machine 2 should be the same as strs in Machine 1.
//
// Implement the encode and decode methods.
//
// You are not allowed to solve the problem using any serialize methods (such as eval).
//
// Constraints:
//
// - 1 <= strs.length <= 200
// - 0 <= strs[i].length <= 200
// - strs[i] contains any possible characters out of 256 valid ASCII characters.
//
// Follow up: Could you write a generalized algorithm to work on any possible set of characters?
package encodeanddecodestrings

import (
	"strconv"
	"strings"
)

const (
	// separate the preamble from the concatenated strings.
	sepPreamble = '|'
	// separate the lengths from each other in the preamble.
	sepLengths = ','
	// the zero byte, if subtracted from '0' to '9' gives the digit.
	zero = '0'
)

func encode(strs []string) string {
	// Approach: Prefix the concatenated strings with a comma-separated list of their lengths and a separator, and slice them back out by length.
	if strs == nil {
		return ""
	}

	b := &strings.Builder{}

	// preamble: record the length of each string
	for i, str := range strs {
		if i > 0 {
			b.WriteByte(sepLengths)
		}

		b.WriteString(strconv.Itoa(len(str)))
	}

	// separate the preamble
	b.WriteByte(sepPreamble)

	// concatenate the strings
	for _, str := range strs {
		b.WriteString(str)
	}

	return b.String()
}

func decode(str string) []string {
	// extract the preamble
	// NOTE: It doesn't matter if the separator character appears later again,
	// we are getting the index of the first one, which is the actual separator.
	i := strings.IndexByte(str, sepPreamble)
	if i == -1 {
		return nil // we have encoded nil or were given an invalid encoding
	}

	preamble := str[:i]

	res := []string{}
	if preamble == "" {
		return res // empty slice
	}

	i++ // advance to skip the separator

	l := 0
	for _, r := range preamble {
		switch r {
		case sepLengths:
			// finished parsing length, add the string
			res = append(res, str[i:i+l])

			// advance the pointer and reset the length
			i += l
			l = 0
		default:
			// shift original number
			l *= 10
			// add the new number
			l += int(r - zero)
		}
	}

	// add the last string
	res = append(res, str[i:i+l])

	return res
}
