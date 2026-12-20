// Package reversewordsinastring is LeetCode problem 151, Reverse Words in a String.
//
// Reverse the order of the words in a string, separated by single spaces.
//
// https://leetcode.com/problems/reverse-words-in-a-string/
//
// Given an input string s, reverse the order of the words.
//
// A word is defined as a sequence of non-space characters. The words in s will be separated by at least one space.
//
// Return a string of the words in reverse order concatenated by a single space.
//
// Note that s may contain leading or trailing spaces or multiple spaces between two words. The returned string should only have a single space separating the words. Do not include any extra spaces.
//
// Constraints:
//
// - 1 <= s.length <= 10^4
// - s contains English letters (upper-case and lower-case), digits, and spaces ' '.
// - There is at least one word in s.
//
// Follow-up: If the string data type is mutable in your language, can you solve it in-place with O(1) extra space?
package reversewordsinastring

import (
	"bytes"
	"slices"
	"strings"
)

func reverseWords(s string) string {
	// Approach: Trim leading spaces, reverse the whole string and then each word in place, and compact repeated spaces.
	bs := []byte(s)

	// trim left space
	bs = bs[bytes.IndexFunc(bs, nonSpace):]

	// reverse the whole text
	slices.Reverse(bs)

	// reverse back each word
	wordStart := -1
	for i, b := range append(bs, ' ') {
		switch b {
		case ' ':
			if wordStart > -1 {
				slices.Reverse(bs[wordStart:i])
				wordStart = -1
			}
		default:
			if wordStart == -1 {
				wordStart = i
			}
		}
	}

	// trim space between words
	writeIdx := 0
	lastSpace := -1

	for i, b := range bs {
		switch b {
		case ' ':
			if lastSpace == i-1 {
				lastSpace++
				continue
			}

			lastSpace = i
		default:
		}

		bs[writeIdx] = b
		writeIdx++
	}

	return string(bs[:writeIdx]) // trim right space
}

func nonSpace(r rune) bool { return r != ' ' }

// alternative solution, takes O(n) space.
func reverseWords2(s string) string {
	words := strings.Fields(s)

	for i, j := 0, len(words)-1; i < j; i, j = i+1, j-1 {
		words[i], words[j] = words[j], words[i]
	}

	return strings.Join(words, " ")
}
