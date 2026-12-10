// Package groupanagrams is LeetCode problem 49, Group Anagrams.
//
// Group anagrams together from an array of strings.
//
// https://leetcode.com/problems/group-anagrams/
//
// Given an array of strings strs, group the anagrams together. You can return the answer in any order.
//
// Constraints:
//
// - 1 <= strs.length <= 10^4
// - 0 <= strs[i].length <= 100
// - strs[i] consists of lowercase English letters.
package groupanagrams

const keyLength = 'z' - 'a' + 1 // runes are between 'a' and 'z'

// Key counts a word's letters, so that anagrams share it.
type Key [keyLength]byte

func groupAnagrams(strs []string) [][]string {
	// Approach: Use a character count as a key to group anagrams.
	idxInGroups := make(map[Key]int, len(strs))
	groups := make([][]string, 0)

	for _, s := range strs {
		// construct a key out of the word by counting how often each character appears
		// takes O(k) with k length of the string
		var key Key
		for _, r := range []byte(s) {
			key[r-'a']++
		}

		// check if the key already exists
		// if so, add to the existing group
		if i, ok := idxInGroups[key]; ok {
			groups[i] = append(groups[i], s)
			continue
		}

		// append the word to the end of the result
		groups = append(groups, []string{s})
		idxInGroups[key] = len(groups) - 1
	}

	return groups
}
