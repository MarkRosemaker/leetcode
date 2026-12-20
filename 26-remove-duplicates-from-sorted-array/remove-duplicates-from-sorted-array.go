// Package removeduplicatesfromsortedarray is LeetCode problem 26, Remove Duplicates from Sorted Array.
//
// Remove duplicates from a sorted array in place and return the number of unique elements.
//
// https://leetcode.com/problems/remove-duplicates-from-sorted-array/
//
// Given an integer array nums sorted in non-decreasing order, remove the duplicates in-place (https://en.wikipedia.org/wiki/In-place_algorithm) such that each unique element appears only once. The relative order of the elements should be kept the same.
//
// Consider the number of unique elements in nums to be k. After removing duplicates, return the number of unique elements k.
//
// The first k elements of nums should contain the unique numbers in sorted order. The remaining elements beyond index k - 1 can be ignored.
//
// Custom Judge:
//
// The judge will test your solution with the following code:
//
//	int[] nums = [...]; // Input array
//	int[] expectedNums = [...]; // The expected answer with correct length
//
//	int k = removeDuplicates(nums); // Calls your implementation
//
//	assert k == expectedNums.length;
//	for (int i = 0; i < k; i++) {
//	    assert nums[i] == expectedNums[i];
//	}
//
// If all assertions pass, then your solution will be accepted.
//
// Constraints:
//
// - 1 <= nums.length <= 3 * 10^4
// - -100 <= nums[i] <= 100
// - nums is sorted in non-decreasing order.
package removeduplicatesfromsortedarray

func removeDuplicates(nums []int) int {
	// Approach: Overwrite the array in place with a write index, keeping each value that differs from the last one kept.
	k := 1 // nums is never empty, and its first value is always kept

	for _, n := range nums[1:] {
		if n != nums[k-1] {
			nums[k] = n
			k++
		}
	}

	return k
}
