// Package majorityfrequencycharacters is LeetCode problem 3692, Majority Frequency Characters.
//
// Return the characters of the largest group of characters that share a frequency.
//
// https://leetcode.com/problems/majority-frequency-characters/
//
// You are given a string s consisting of lowercase English letters.
//
// The frequency group for a value k is the set of characters that appear exactly k times in s.
//
// The majority frequency group is the frequency group that contains the largest number of distinct characters.
//
// Return a string containing all characters in the majority frequency group, in any order. If two or more frequency groups tie for that largest size, pick the group whose frequency k is larger.
//
// Constraints:
//
// - 1 <= s.length <= 100
// - s consists only of lowercase English letters.
package majorityfrequencycharacters

func majorityFrequencyGroup(s string) string {
	// Approach: Count each character, group characters by frequency, and return the largest group, preferring the higher frequency on ties.
	// count frequency of each character
	freq := make(map[rune]int)
	for _, ch := range s {
		freq[ch]++
	}

	// group characters by frequency
	freqGroups := map[int][]rune{}
	for ch, count := range freq {
		freqGroups[count] = append(freqGroups[count], ch)
	}

	// find the group with the largest size, if tie pick the one with larger frequency
	// return the characters in that group as a string
	maxFreq := 0
	result := []rune{}
	for k, group := range freqGroups {
		if len(group) > len(result) ||
			(len(group) == len(result) && k > maxFreq) {
			result = group
			maxFreq = k
		}
	}

	return string(result)
}
