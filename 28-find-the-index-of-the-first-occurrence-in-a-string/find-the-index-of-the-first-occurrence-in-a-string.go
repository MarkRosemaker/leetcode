// Package findtheindexofthefirstoccurrenceinastring is LeetCode problem 28, Find the Index of the First Occurrence in a String.
//
// Return the index of the first occurrence of needle in haystack, or -1.
//
// https://leetcode.com/problems/find-the-index-of-the-first-occurrence-in-a-string/
//
// Given two strings needle and haystack, return the index of the first occurrence of needle in haystack, or -1 if needle is not part of haystack.
//
// Constraints:
//
// - 1 <= haystack.length, needle.length <= 10^4
// - haystack and needle consist of only lowercase English characters.
package findtheindexofthefirstoccurrenceinastring

func strStr(haystack, needle string) int {
	// Approach: Brute force: compare the needle against every substring of the haystack of the same length, starting from the left.
	for start := range haystack {
		end := start + len(needle)
		if len(haystack) < end {
			break
		}

		if haystack[start:end] == needle {
			return start
		}
	}

	return -1

	// Alternative:
	// return strings.Index(haystack, needle)
}
