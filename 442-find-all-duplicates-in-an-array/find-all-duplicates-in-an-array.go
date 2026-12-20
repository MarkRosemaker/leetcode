// Package findallduplicatesinanarray is LeetCode problem 442, Find All Duplicates in an Array.
//
// Return all integers that appear twice in an array of integers in [1, n], in O(n) time and constant space.
//
// https://leetcode.com/problems/find-all-duplicates-in-an-array/
//
// Given an integer array nums of length n where all the integers of nums are in the range [1, n] and each integer appears at most twice, return an array of all the integers that appears twice.
//
// # You must write an algorithm that runs in O(n) time and uses only constant auxiliary space, excluding the space needed to store the output
//
// Constraints:
//
// - n == nums.length
// - 1 <= n <= 10^5
// - 1 <= nums[i] <= n
// - Each element in nums appears once or twice.
package findallduplicatesinanarray

func findDuplicates(nums []int) []int {
	// Approach: Mark each value as seen by negating the element at its index, reporting a value whose slot is already negative.
	res := []int{}

	for _, num := range nums {
		if j := abs(num) - 1; nums[j] < 0 {
			// If the value at index j is negative, it means we have seen this number before
			// So we add the absolute value of num to the result
			res = append(res, abs(num))
		} else {
			// Otherwise, we negate the value at index j to mark it as seen
			nums[j] = -nums[j]
		}
	}

	return res
}

// abs returns the absolute value of x.
func abs(x int) int {
	if x < 0 {
		return -x
	}

	return x
}

func findDuplicates2(nums []int) []int {
	for i, n := 0, len(nums); i < n; {
		if j := nums[i] - 1; j != nums[j]-1 {
			// Swap nums[i] with nums[j] if it's not already in the right place
			nums[i], nums[j] = nums[j], nums[i]
		} else {
			i++
		}
	}

	res := []int{}
	for i, num := range nums {
		if num-1 != i {
			res = append(res, num)
		}
	}

	return res
}
