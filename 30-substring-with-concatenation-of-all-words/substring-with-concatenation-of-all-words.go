// Package substringwithconcatenationofallwords is LeetCode problem 30, Substring with Concatenation of All Words.
//
// Find the starting indices of substrings of s that concatenate all the words in any order.
//
// https://leetcode.com/problems/substring-with-concatenation-of-all-words/
//
// You are given a string s and an array of strings words. All the strings of words are of the same length.
//
// A concatenated string is a string that exactly contains all the strings of any permutation of words concatenated.
//
// - For example, if words = ["ab","cd","ef"], then "abcdef", "abefcd", "cdabef", "cdefab", "efabcd", and "efcdab" are all concatenated strings. "acdbef" is not a concatenated string because it is not the concatenation of any permutation of words.
//
// Return an array of the starting indices of all the concatenated substrings in s. You can return the answer in any order.
//
// Constraints:
//
// - 1 <= s.length <= 10^4
// - 1 <= words.length <= 5000
// - 1 <= words[i].length <= 30
// - s and words[i] consist of lowercase English letters.
package substringwithconcatenationofallwords

func findSubstring(s string, words []string) []int {
	// Approach: Slide a window of whole words for each offset within a word length, counting words and shrinking from the left on excess.
	lenWord := len(words[0])
	numWords := len(words)
	end := len(s) - lenWord

	// Create a map to count occurrences of each word in `words`.
	freq := make(map[string]int, numWords)
	for _, word := range words {
		freq[word]++
	}

	var res []int

	// Loop through each possible starting offset for the words in `s`.
	for offset := range lenWord {
		size := 0
		seen := make(map[string]int)

		// Iterate through the string `s` starting from `offset`.
		for i := offset; i <= end; i += lenWord {
			word := s[i : i+lenWord]

			// Check if the word is in the list of words.
			if _, ok := freq[word]; !ok {
				clear(seen)

				size = 0
				continue
			}

			// Record that we encountered a valid word.
			size++
			seen[word]++

			// Invalid window => decrease window by word until valid
			for seen[word] > freq[word] {
				firstWordIdx := i - (size-1)*lenWord
				firstWord := s[firstWordIdx : firstWordIdx+lenWord]
				size--
				seen[firstWord]--
			}

			// If the size of the window matches the number of words, we found a valid substring.
			// Record the starting index of this substring.
			if size == len(words) {
				res = append(res, i-(size-1)*lenWord)
			}
		}
	}

	return res
}
