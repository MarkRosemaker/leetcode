// Package findtheleastfrequentdigit is LeetCode problem 3663, Find The Least Frequent Digit.
//
// Return the digit that occurs least often in an integer, choosing the smallest on a tie.
//
// https://leetcode.com/problems/find-the-least-frequent-digit/
//
// Given an integer n, find the digit that occurs least frequently in its decimal representation. If multiple digits have the same frequency, choose the smallest digit.
//
// Return the chosen digit as an integer.
//
// The frequency of a digit x is the number of times it appears in the decimal representation of n.
//
// Constraints:
//
// - 1 <= n <= 2^31 - 1
package findtheleastfrequentdigit

const base = 10

func getLeastFrequentDigit(n int) int {
	// Approach: Count each digit's occurrences and return the smallest digit with the lowest nonzero count.
	freq := make([]int, base)

	// Count the frequency of each digit
	for n > 0 {
		freq[n%base]++
		n /= base
	}

	// Find the least frequent digit
	leastFrequent := -1
	for i, count := range freq {
		if count > 0 && (leastFrequent == -1 ||
			count < freq[leastFrequent]) {
			leastFrequent = i
		}
	}

	return leastFrequent
}
