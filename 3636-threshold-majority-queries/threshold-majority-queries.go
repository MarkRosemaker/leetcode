// Package thresholdmajorityqueries is LeetCode problem 3636, Threshold Majority Queries.
//
// Return, for each query, the most frequent element of a subarray that appears at least threshold times, or -1.
//
// https://leetcode.com/problems/threshold-majority-queries/
//
// You are given an integer array nums of length n and an array queries, where queries[i] = [l_i, r_i, threshold_i].
//
// Return an array of integers ans where ans[i] is equal to the element in the subarray nums[l_i...r_i] that appears at least threshold_i times, selecting the element with the highest frequency (choosing the smallest in case of a tie), or -1 if no such element exists.
//
// Constraints:
//
// - 1 <= nums.length == n <= 10^4
// - 1 <= nums[i] <= 10^9
// - 1 <= queries.length <= 5 * 10^4
// - queries[i] = [l_i, r_i, threshold_i]
// - 0 <= l_i <= r_i < n
// - 1 <= threshold_i <= r_i - l_i + 1
package thresholdmajorityqueries

import (
	"math"
	"slices"
)

// query represents a single query for Mo's algorithm processing.
// [l, r): left-closed, right-open interval.
// bid: block id for Mo's sorting.
// threshold: minimum frequency required.
// qid: original query index.
type query struct {
	l, r      int
	blockID   int
	threshold int
	queryIdx  int
}

func subarrayMajority(nums []int, queries [][]int) []int {
	n, m := len(nums), len(queries)

	// Map each unique number to its first occurrence index
	uniq := make(map[int]int, n)
	// Generate a mapping from index to unique id
	indexToID := make([]int, n)

	id := 0
	for i, num := range nums {
		if firstIdx, ok := uniq[num]; ok {
			// Reuse the id of the first occurrence
			indexToID[i] = indexToID[firstIdx]
			continue
		}

		uniq[num] = i     // Store the first occurrence index
		indexToID[i] = id // Assign a new id for this unique number
		id++
	}

	// Frequency counter for each compressed value
	freq := make([]int, len(uniq))
	maxFreq, minVal := 0, 0 // Track max frequency and corresponding value

	// Helper to add an index to the current interval and update majority info
	add := func(i int) {
		id := indexToID[i] // Get id for nums[i]
		freq[id]++         // Increment frequency for this value

		// Update majority tracking:
		if count := freq[id]; count > maxFreq {
			// New max frequency found, update both maxFreq and minVal
			maxFreq, minVal = count, nums[i]
		} else if count == maxFreq {
			// Tie for max frequency, choose the smallest value
			minVal = min(minVal, nums[i])
		}
	}

	ans := make([]int, m)

	// Block size for Mo's algorithm: sqrt decomposition
	blockSize := int(math.Ceil(float64(n) / math.Sqrt(float64(m))))

	qs := []query{}
	for i, q := range queries {
		l, r, threshold := q[0], q[1]+1, q[2] // left-closed, right-open interval

		// If interval is small, brute-force directly
		if r-l > blockSize {
			// Large interval: process later
			qs = append(qs, query{
				l:         l,
				r:         r,
				blockID:   l / blockSize,
				threshold: threshold,
				queryIdx:  i,
			})

			continue
		}

		// Small interval: brute-force count
		for j := l; j < r; j++ {
			add(j)
		}

		if maxFreq >= threshold {
			ans[i] = minVal
		} else {
			ans[i] = -1
		}

		// Reset frequency counter for next query
		for _, v := range indexToID[l:r] {
			freq[v]--
		}

		maxFreq = 0
	}

	// Sort large queries by block id and right endpoint (Mo's algorithm order)
	slices.SortFunc(qs, func(a, b query) int {
		if a.blockID != b.blockID {
			return a.blockID - b.blockID
		}

		return a.r - b.r
	})

	r := 0
	for i, q := range qs {
		// l0: start of the next block
		l0 := (q.blockID + 1) * blockSize
		if i == 0 || q.blockID > qs[i-1].blockID { // New block: reset counters
			r = l0 // Start moving right endpoint from l0

			clear(freq)

			maxFreq = 0
		}

		// Extend right endpoint from r to q.r (right-open)
		for ; r < q.r; r++ {
			add(r)
		}

		// Temporarily add left part [q.l, l0) to cover full query interval
		tmpMaxCnt, tmpMinVal := maxFreq, minVal

		for l := q.l; l < l0; l++ {
			add(l)
		}

		if maxFreq >= q.threshold {
			ans[q.queryIdx] = minVal
		} else {
			ans[q.queryIdx] = -1
		}

		// Rollback left part to restore state for next query
		maxFreq, minVal = tmpMaxCnt, tmpMinVal

		for _, v := range indexToID[q.l:l0] {
			freq[v]--
		}
	}

	return ans
}

// Key points:
// - Small intervals are handled directly for speed.
// - Large intervals are processed offline using a Mo's algorithm-like approach for efficiency.
// - Frequency counts and majority tracking are updated incrementally as the interval changes.
// - Coordinate compression enables efficient frequency counting even for large value ranges.
