// Package wordbreak is LeetCode problem 139, Word Break.
//
// Return true if the string can be segmented into a space-separated sequence of one or more dictionary words.
//
// https://leetcode.com/problems/word-break/
//
// Given a string s and a dictionary of strings wordDict, return true if s can be segmented into a space-separated sequence of one or more dictionary words.
//
// Note that the same word in the dictionary may be reused multiple times in the segmentation.
//
// Constraints:
//
// - 1 <= s.length <= 300
// - 1 <= wordDict.length <= 1000
// - 1 <= wordDict[i].length <= 20
// - s and wordDict[i] consist of only lowercase English letters.
// - All the strings of wordDict are unique.
package wordbreak

import "sort"

// per the constrains, each word is not very long.
const maxWordLen = 20

func wordBreak(s string, wordDict []string) bool {
	// Approach: Use dynamic programming to check if each substring can be segmented into dictionary words.
	// prepare dictionary for quick lookup:
	// - index: size of the words
	// - values: map of existing words of same size
	dict := make([]map[string]bool, maxWordLen+1)
	wordSizes := make([]int, 0, maxWordLen)

	// set all words as entries in a map for its size
	for _, word := range wordDict {
		size := len(word)

		// if needed, init the map
		if dict[size] == nil {
			dict[size] = map[string]bool{word: true}
			wordSizes = append(wordSizes, size)
			continue
		}

		// mark word as existing
		dict[size][word] = true
	}

	sort.Ints(wordSizes)

	reachable := make([]bool, len(s)+1)
	reachable[0] = true // we can always reach 0 (no words)

	for start := range len(s) {
		if !reachable[start] {
			continue // can't reach start
		}

		for _, size := range wordSizes {
			end := start + size

			// index check
			if len(s) < end {
				break // the words just get bigger from here
			}

			// known result
			// or does not begin with any known word of this size
			if reachable[end] || !dict[size][s[start:end]] {
				continue
			}

			if end == len(s) {
				return true // we reached the end and know we can break s into words
			}

			// found a new point we can reach
			reachable[end] = true
		}
	}

	return false // never reached the end
}
