// Package partitionequalsubsetsum is LeetCode problem 416, Partition Equal Subset Sum.
//
// Determine if an array can be partitioned into two subsets with equal sums.
//
// https://leetcode.com/problems/partition-equal-subset-sum/
//
// Given an integer array nums, return true if you can partition the array into two subsets such that the sum of the elements in both subsets is equal or false otherwise.
//
// Constraints:
//
// - 1 <= nums.length <= 200
// - 1 <= nums[i] <= 100
package partitionequalsubsetsum

func canPartition(nums []int) bool {
	// Approach: Halve the total and mark reachable subset sums in a boolean array, updated backwards per number, stopping once the half is reached.
	// calculate the sum of all numbers
	sum := 0
	for _, n := range nums {
		sum += n
	}

	// can't be partitioned if the sum is odd
	if sum%2 != 0 {
		return false
	}

	// half the sum to get the sum we need for one partition
	sum /= 2

	reachable := make([]bool, sum+1) // array to mark reachable numbers
	reachable[0] = true              // zero is reachable for sure (no elements in partition)

	for _, n := range nums {
		// if the sum is reachable by adding n to the partition, we are done
		if 0 <= sum-n && reachable[sum-n] {
			return true
		}

		// check other combinations in reverse order
		for i := sum - n - 1; -1 < i; i-- {
			// if we can reach i, we can also reach i+n by adding n to the partition
			if reachable[i] &&
				// check if the value is already true to save an unnecessary assignment
				!reachable[i+n] {
				reachable[i+n] = true
			}
		}
	}

	return false
}
