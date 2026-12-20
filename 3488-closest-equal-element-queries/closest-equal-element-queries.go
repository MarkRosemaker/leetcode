// Package closestequalelementqueries is LeetCode problem 3488, Closest Equal Element Queries.
//
// Return, for each queried index of a circular array, the distance to the closest other index with the same value, or -1.
//
// https://leetcode.com/problems/closest-equal-element-queries/
//
// You are given a circular array nums and an array queries.
//
// For each query i, you have to find the following:
//
// - The minimum distance between the element at index queries[i] and any other index j in the circular array, where nums[j] == nums[queries[i]]. If no such index exists, the answer for that query should be -1.
//
// Return an array answer of the same size as queries, where answer[i] represents the result for query i.
//
// Constraints:
//
// - 1 <= queries.length <= nums.length <= 10^5
// - 1 <= nums[i] <= 10^6
// - 0 <= queries[i] < nums.length
package closestequalelementqueries

const maxNum = 1e6

func solveQueries(nums, queries []int) []int {
	// Approach: Pass over the array twice, the second time wrapping around, recording each index's nearest equal element, then answer lookups.
	n := len(nums)

	// dist[i] will hold the minimal circular distance from index i
	// to any other index j where nums[j] == nums[i].
	// Initialize with n (larger than any possible circular distance, which is ≤ n/2).
	dist := make([]int, n)
	for i := range n {
		dist[i] = n
	}

	// seen stores the most recent index where each value appeared.
	seen := [maxNum + 1]int{}
	for i := range seen {
		seen[i] = -1
	}

	// First pass: left to right
	for i, num := range nums {
		// If this number was seen before, compute the forward distance i - prev
		if prev := seen[num]; prev != -1 {
			d := i - prev

			// Update both ends: the current index and the previous one
			dist[i] = min(dist[i], d)
			dist[prev] = min(dist[prev], d)
		}

		seen[num] = i
	}

	// Second pass: circular wrap
	// We treat the array as if it were repeated, so indices in the “virtual” copy
	// are i + n. This captures distances that go from the end back to the beginning.
	for i, num := range nums {
		// prev now holds the last stored index (which may have been increased by n
		// during previous iterations of this second pass).
		if prev := seen[num]; prev != -1 {
			// d = (current virtual index) - (previous stored index)
			// Since previous might already have been shifted by n, this computes
			// the circular distance correctly.
			d := i + n - prev
			dist[i] = min(dist[i], d)

			// The previous index might have been stored as i_original + n.
			// Convert it back to the original index by taking modulo n.
			prevIdx := prev % n
			dist[prevIdx] = min(dist[prevIdx], d)
		}

		// Store the current index shifted by n, so that in the next iteration
		// we can compute the distance from a later occurrence back to this one.
		seen[num] = i + n
	}

	// Answer queries
	answer := make([]int, len(queries))
	for i, q := range queries {
		if dist[q] == n {
			// No other equal element found
			answer[i] = -1
		} else {
			answer[i] = dist[q]
		}
	}

	return answer
}
