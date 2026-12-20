// Package wigglesortii is LeetCode problem 324, Wiggle Sort II.
//
// Reorder an array so that nums[0] < nums[1] > nums[2] < nums[3] and so on.
//
// https://leetcode.com/problems/wiggle-sort-ii/
//
// Given an integer array nums, reorder it such that nums[0] < nums[1] > nums[2] < nums[3]....
//
// You may assume the input array always has a valid answer.
//
// Constraints:
//
// - 1 <= nums.length <= 5 * 10^4
// - 0 <= nums[i] <= 5000
// - It is guaranteed that there will be an answer for the given input nums.
//
// Follow Up: Can you do it in O(n) time and/or in-place with O(1) extra space?
package wigglesortii

const (
	rangeMin   = 0
	rangeMax   = 5000
	rangeWidth = rangeMax - rangeMin + 1
)

func wiggleSort(nums []int) {
	// Approach: Count values, split the counts into a lower and an upper half, then fill even and odd indices from each half in descending order.
	n := len(nums)

	// Count all numbers.
	count := [rangeWidth]int{}
	for _, num := range nums {
		count[num]++
	}

	// Split the count into lower and higher numbers
	lower, higher := [rangeWidth]int{}, [rangeWidth]int{}

	// Keep track of how many numbers we put in the lower half
	leftForLower := (n + 1) / 2
	for num, c := range count {
		if leftForLower < c {
			lower[num] = leftForLower
			higher[num] = c - leftForLower
			leftForLower = 0
			continue
		}

		lower[num] = c
		leftForLower -= c
	}

	l, r := rangeMax, rangeMax
	for k := range n {
		if k%2 == 0 {
			// Use elements from the smaller half for even-indexed positions in nums.
			for lower[l] == 0 {
				l--
			}

			nums[k] = l
			lower[l]--
		} else {
			// Use elements from the larger half for odd-indexed positions in nums.
			for higher[r] == 0 {
				r--
			}

			nums[k] = r
			higher[r]--
		}
	}
}
