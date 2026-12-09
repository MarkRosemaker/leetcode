// Package findtheindexofthefirstoccurrenceinastring solves Find the Index of the First Occurrence in a String.
package findtheindexofthefirstoccurrenceinastring

// TODO: summarize the problem in one line.
//
// https://leetcode.com/problems/find-the-index-of-the-first-occurrence-in-a-string/
//
// Given two strings needle and haystack, return the index of the first occurrence of needle in haystack, or -1 if needle is not part of haystack.
//
// Constraints:
//
// - 1 <= haystack.length, needle.length <= 10^4
// - haystack and needle consist of only lowercase English characters.
func strStr(haystack, needle string) int {
	// Approach:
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
