// Package longestrepeatingcharacterreplacement is LeetCode problem 424, Longest Repeating Character Replacement.
//
// Return the length of the longest substring containing the same letter after performing at most k character replacements.
//
// https://leetcode.com/problems/longest-repeating-character-replacement/
//
// You are given a string s and an integer k. You can choose any character of the string and change it to any other uppercase English character. You can perform this operation at most k times.
//
// Return the length of the longest substring containing the same letter you can get after performing the above operations.
//
// Constraints:
//
// - 1 <= s.length <= 10^5
// - s consists of only uppercase English letters.
// - 0 <= k <= s.length
package longestrepeatingcharacterreplacement

func characterReplacement(s string, k int) int {
	// Approach: Use a sliding window to maintain the longest substring with the same letter after performing at most k replacements.
	// count the occurance of each uppercase letter
	count := make([]int, 'Z'+1)

	var res, maxCount, left int

	for right, letter := range []byte(s) {
		// increment the count of this character
		count[letter]++

		// update the maximum character count
		maxCount = max(maxCount, count[letter])

		// Check if we can change enough letters so that the substring is a solution
		if curLen := right - left + 1; curLen <= k+maxCount {
			res = max(res, curLen)
			continue
		}

		// Move left pointer
		count[s[left]]--
		left++

		// NOTE: When we decrement, we dont have to update max variable as reducing max variable wont have any effect on end result
	}

	return res
}
