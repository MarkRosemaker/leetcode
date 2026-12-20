// Package ransomnote is LeetCode problem 383, Ransom Note.
//
// Determine if ransomNote can be constructed from the letters of magazine, using each letter once.
//
// https://leetcode.com/problems/ransom-note/
//
// Given two strings ransomNote and magazine, return true if ransomNote can be constructed by using the letters from magazine and false otherwise.
//
// Each letter in magazine can only be used once in ransomNote.
//
// Constraints:
//
// - 1 <= ransomNote.length, magazine.length <= 10^5
// - ransomNote and magazine consist of lowercase English letters.
package ransomnote

const numLetters = 'z' - 'a' + 1

func canConstruct(ransomNote, magazine string) bool {
	// Approach: Count the magazine's letters, then spend one count per letter of the note, failing when one runs out.
	letters := [numLetters]int{}
	for _, r := range magazine {
		letters[r-'a']++
	}

	for _, r := range ransomNote {
		if letters[r-'a'] == 0 {
			return false
		}

		letters[r-'a']--
	}

	return true
}
