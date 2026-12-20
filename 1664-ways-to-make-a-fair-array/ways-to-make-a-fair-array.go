// Package waystomakeafairarray is LeetCode problem 1664, Ways to Make a Fair Array.
//
// Return the number of indices whose removal leaves the odd- and even-indexed sums equal.
//
// https://leetcode.com/problems/ways-to-make-a-fair-array/
//
// You are given an integer array nums. You can choose exactly one index (0-indexed) and remove the element. Notice that the index of the elements may change after the removal.
//
// For example, if nums = [6,1,7,4,1]:
//
// - Choosing to remove index 1 results in nums = [6,7,4,1].
// - Choosing to remove index 2 results in nums = [6,1,4,1].
// - Choosing to remove index 4 results in nums = [6,1,7,4].
//
// An array is fair if the sum of the odd-indexed values equals the sum of the even-indexed values.
//
// Return the number of indices that you could choose such that after the removal, nums is fair.
//
// Constraints:
//
// - 1 <= nums.length <= 10^5
// - 1 <= nums[i] <= 10^4
package waystomakeafairarray

func waysToMakeFair(nums []int) int {
	// Approach: Track the difference of even- and odd-indexed sums after removing each index, updating it in constant time as the index moves.
	// Calculate the difference between odd and even sums, excluding the first element
	diff := 0
	for i, num := range nums[1:] {
		if i%2 == 0 {
			diff += num
		} else {
			diff -= num
		}
	}

	// Check if by removing the element at index 0 makes the array fair
	res := 0
	if diff == 0 {
		res++
	}

	// Progressively add the last element back in and remove the next element
	for i, num := range nums[1:] {
		if i%2 == 0 {
			// Add the number we removed last time to the left part
			// Remove the number from the right part
			diff += nums[i] - num
		} else {
			diff -= nums[i] - num
		}

		if diff == 0 {
			res++
		}
	}

	return res
}
