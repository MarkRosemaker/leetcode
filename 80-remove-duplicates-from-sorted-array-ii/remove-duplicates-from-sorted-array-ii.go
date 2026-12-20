// Package removeduplicatesfromsortedarrayii is LeetCode problem 80, Remove Duplicates from Sorted Array II.
//
// Remove duplicates from a sorted array in place so that each value appears at most twice, and return the new length.
//
// https://leetcode.com/problems/remove-duplicates-from-sorted-array-ii/
//
// You are given an integer array nums sorted in non-decreasing order, remove some duplicates in-place (https://en.wikipedia.org/wiki/In-place_algorithm) such that each unique element appears at most twice. The relative order of the elements should be kept the same.
//
// Since it is impossible to change the length of the array in some languages, you must instead have the result be placed in the first part of the array nums. More formally, if there are k elements after removing the duplicates, then the first k elements of nums should hold the final result. It does not matter what you leave beyond the first k elements.
//
// Return k after placing the final result in the first k slots of nums.
//
// Do not allocate extra space for another array. You must do this by modifying the input array in-place (https://en.wikipedia.org/wiki/In-place_algorithm) with O(1) extra memory.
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
// - -10^4 <= nums[i] <= 10^4
// - nums is sorted in non-decreasing order.
package removeduplicatesfromsortedarrayii

import "slices"

const maxAllowedDups = 2

func removeDuplicates(nums []int) int {
	// Approach: Overwrite the array in place with a write index, keeping each value at most twice and skipping further repeats.
	// NOTE: Because of the constraints, the input array will never be empty
	// if len(nums) == 0 {
	// 	return 0
	// }
	curr := nums[0]

	writeIdx := 1
	count := 1
	for _, n := range nums[1:] {
		if curr == n {
			count++

			if count > maxAllowedDups {
				continue // don't write
			}
		} else {
			curr = n
			count = 1
		}

		nums[writeIdx] = n
		writeIdx++
	}

	return writeIdx
}

func removeDuplicatesRecursion(nums []int) int {
	// NOTE: Because of the constraints, the input array will never be empty
	// if len(nums) == 0 {
	// 	return 0
	// }

	// check how many duplicates there are of the first number
	first := nums[0]
	idxDiff := slices.IndexFunc(nums[1:], func(v int) bool {
		return v != first
	})
	if idxDiff == -1 {
		// all numbers are the same
		return min(len(nums), maxAllowedDups)
	}

	numDups := idxDiff + 1

	// check if the number of duplicates is within the allowed limit
	if dupExcess := numDups - maxAllowedDups; dupExcess > 0 {
		// shift the rest of the numbers to the front
		copy(nums[maxAllowedDups:], nums[numDups:])

		// remove the duplicates from the rest of the numbers
		return removeDuplicatesRecursion(nums[maxAllowedDups:len(nums)-dupExcess]) + maxAllowedDups
	}

	// remove the duplicates from the rest of the numbers
	return removeDuplicatesRecursion(nums[numDups:]) + numDups
}
