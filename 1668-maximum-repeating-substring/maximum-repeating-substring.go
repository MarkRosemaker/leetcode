// Package maximumrepeatingsubstring is LeetCode problem 1668, Maximum Repeating Substring.
//
// Return the maximum number of times word repeats consecutively in sequence.
//
// https://leetcode.com/problems/maximum-repeating-substring/
//
// For a string sequence, a string word is k-repeating if word concatenated k times is a substring of sequence. The word's maximum k-repeating value is the highest value k where word is k-repeating in sequence. If word is not a substring of sequence, word's maximum k-repeating value is 0.
//
// Given strings sequence and word, return the maximum k-repeating value of word in sequence.
//
// Constraints:
//
// - 1 <= sequence.length <= 100
// - 1 <= word.length <= 100
// - sequence and word contains only lowercase English letters.
package maximumrepeatingsubstring

func maxRepeating(sequence, word string) int {
	// Approach: For each offset, step through the sequence in word-length chunks and count the longest run of chunks equal to the word.
	// Initialize the result and the lengths
	res := 0
	lenSeq, lenWord := len(sequence), len(word)

	// Loop over all possible offsets
	for offset := range lenWord {
		// Initialize a value for k
		k := 0

		for start := offset; start+lenWord-1 < lenSeq; start += lenWord {
			if sequence[start:start+lenWord] == word {
				// The word was found in the sequence, increment k
				k++
			} else {
				// The word was not found, save the current k and reset it
				res = max(res, k)
				k = 0
			}
		}

		// Save the current k
		res = max(res, k)
	}

	return res
}
