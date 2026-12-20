// Package findthemostcommonresponse is LeetCode problem 3527, Find the Most Common Response.
//
// Return the most common survey response across all days, counting each response once per day.
//
// https://leetcode.com/problems/find-the-most-common-response/
//
// You are given a 2D string array responses where each responses[i] is an array of strings representing survey responses from the i^th day.
//
// Return the most common response across all days after removing duplicate responses within each responses[i]. If there is a tie, return the lexicographically smallest response.
//
// Constraints:
//
// - 1 <= responses.length <= 1000
// - 1 <= responses[i].length <= 1000
// - 1 <= responses[i][j].length <= 10
// - responses[i][j] consists of only lowercase English letters
package findthemostcommonresponse

func findCommonResponse(responses [][]string) string {
	// Approach: Count each response once per day using a set, then pick the most frequent one, breaking ties by the smallest string.
	freq := make(map[string]int)
	for _, resp := range responses {
		seen := make(map[string]bool)
		for _, r := range resp {
			seen[r] = true
		}

		for key := range seen {
			freq[key]++
		}
	}

	res := ""
	maxFreq := 0
	for r, v := range freq {
		if v > maxFreq {
			maxFreq = v
			res = r
		} else if v == maxFreq && r < res {
			res = r
		}
	}

	return res
}
