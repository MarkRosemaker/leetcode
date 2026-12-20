// Package hindex is LeetCode problem 274, H-Index.
//
// Return a researcher's h-index from the citations of their papers.
//
// https://leetcode.com/problems/h-index/
//
// Given an array of integers citations where citations[i] is the number of citations a researcher received for their i^th paper, return the researcher's h-index.
//
// According to the definition of h-index on Wikipedia (https://en.wikipedia.org/wiki/H-index): The h-index is defined as the maximum value of h such that the given researcher has published at least h papers that have each been cited at least h times.
//
// Constraints:
//
// - n == citations.length
// - 1 <= n <= 5000
// - 0 <= citations[i] <= 1000
package hindex

import (
	"slices"
)

func hIndex(citations []int) int {
	// Approach: Bucket papers by citation count capped at n, then scan from the top, accumulating papers until their count reaches h.
	n := len(citations)

	// put papers in buckets according to their citations
	citationBuckets := make([]int, n+1)
	for _, citation := range citations {
		// min: there’s no need to count citation times beyond n
		citationBuckets[min(citation, n)]++
	}

	// sum the papers that have at least h citations
	cumulativePapers := 0
	for h, papers := range slices.Backward(citationBuckets) {
		cumulativePapers += papers
		if cumulativePapers >= h {
			return h // conditions fulfilled
		}
	}

	// NOTE: unreachable because the loop guarantees a return for a valid h-index
	// At h = 0, cumulativePapers will equal the total number of papers, satisfying cumulativePapers >= h.
	return 0
}
