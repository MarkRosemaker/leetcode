// Package mergesortedarray is LeetCode problem 88, Merge Sorted Array.
//
// Merge two sorted arrays into the first one, in sorted order.
//
// https://leetcode.com/problems/merge-sorted-array/
//
// You are given two integer arrays nums1 and nums2, sorted in non-decreasing order, and two integers m and n, representing the number of elements in nums1 and nums2 respectively.
//
// Merge nums1 and nums2 into a single array sorted in non-decreasing order.
//
// The final sorted array should not be returned by the function, but instead be stored inside the array nums1. To accommodate this, nums1 has a length of m + n, where the first m elements denote the elements that should be merged, and the last n elements are set to 0 and should be ignored. nums2 has a length of n.
//
// Constraints:
//
// - nums1.length == m + n
// - nums2.length == n
// - 0 <= m, n <= 200
// - 1 <= m + n <= 200
// - -10^9 <= nums1[i], nums2[j] <= 10^9
//
// Follow up: Can you come up with an algorithm that runs in O(m + n) time?
package mergesortedarray

func merge(nums1 []int, m int, nums2 []int, n int) {
	// Approach: Recurse along nums1, keeping its front when smaller or shifting it right to insert the front of nums2.
	switch {
	case n == 0: // nothing to merge
	case m == 0: // nums1 is empty
		copy(nums1, nums2) // copy nums2 into nums1
	case nums1[0] <= nums2[0]: // nums1[0] is smaller or equal, can stay in place
		merge(nums1[1:], m-1, nums2, n)
	default: // nums2[0] is smaller, move it to the front
		copy(nums1[1:m+1], nums1[:m]) // shift nums1 to the right
		nums1[0] = nums2[0]           // set nums2[0] to the front
		merge(nums1[1:], m, nums2[1:], n-1)
	}
}
